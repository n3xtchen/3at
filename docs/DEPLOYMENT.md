# 3at 部署与运维手册

生产环境通过 Docker Compose 运行 5 个容器：无状态应用层（`cloudflared`、`web`、`backend`）与有状态数据层（`mysql`、`redis`）。所有运维入口收口在 `deploy/Makefile`（执行 `make -f deploy/Makefile` 查看完整命令），与根目录本地开发 `Makefile` 隔离。不传 `VPS_HOST` 在本机执行（`ENV_FILE` 默认 `.env`），传入 `VPS_HOST` 在远端执行（`ENV_FILE` 默认 `.env.prod`）：

```bash
make -f deploy/Makefile <target> VPS_HOST=<VPS_IP> VPS_USER=<USER>
```

- 可选覆盖：`ENV_FILE`、`VPS_PORT`（`22`）、`VPS_DEPLOY_DIR`（`/opt/3at`）、`LOCAL_ENV_FILE`（`~/.config/3at/.env.prod`）、`KEEP_RELEASES`（`5`）。
- `sync` 使用 `rsync --delete`，排除远端 `.env*`、`data/` 与 `backups/`，不会覆盖生产密钥、菜单数据与历史备份。

## 场景速查

以下命令默认前缀为 `make -f deploy/Makefile`：

| 场景 | 目标命令 | 影响范围 | 说明 |
| --- | --- | --- | --- |
| 常规代码升级 | `release` | `backend`、`web` | `check` → `sync` → `redeploy` |
| 热修快速发布 | `deploy` | `backend`、`web` | 跳过本地 `check`，`sync` → `redeploy` |
| 比对 / 推送 `.env` | `diff-env` / `push-env` | 远端 `.env.prod` | 单向推送，覆盖前自动备份并设 `600` 权限 |
| 原地重编 / 改前端变量 | `redeploy` | `backend`、`web` | 不传代码，重编前后端使构建期变量生效 |
| 改后端 `.env` | `reload-env` | 变量变更的容器 | 不传代码、不重新 build |
| 改 Nginx 配置 | `reload-nginx` | `web` | 同步后校验并零停机热重载 |
| 升应用层镜像 | `upgrade-app-images` | `backend`、`web`、`cloudflared` | 不碰数据库，按 `KEEP_RELEASES` 清理旧镜像 |
| 升数据库与缓存 | `upgrade-db-images` | `mysql`、`redis` | 升级前强制 `mysqldump` 备份，失败中止 |
| 应用版本回滚 | `rollback TAG=<tag>` | `backend`、`web` | 秒级切回本地历史镜像 |
| 更新菜单数据 | `import-menu` | 无重启 | 容器内幂等导入，零停机 |
| 维护窗口切流量 | `tunnel-stop` / `tunnel-start` | 仅公网入口 | 停启 `cloudflared`，不影响内部服务 |

## 首次部署（新机器冷启动）

- 同步代码：`make -f deploy/Makefile sync VPS_HOST=<VPS_IP> VPS_USER=<USER>`。
- 准备并推送 `.env.prod`：在仓库外创建 `~/.config/3at/.env.prod`（对照 `.env.prod.example` 填写并备份到密码管理器），执行 `make -f deploy/Makefile push-env VPS_HOST=<VPS_IP> VPS_USER=<USER>`；Cloudflare Zero Trust 的 Public Hostname 指向 `http://web:8081`。
- 拉起全部服务：`make -f deploy/Makefile redeploy VPS_HOST=<VPS_IP> VPS_USER=<USER>`（单实例部署下，后端启动自动执行幂等 `AutoMigrate`，仅建表与加字段、不写入测试数据）。
- 上传菜单文件到目标主机 `data/`（`menu.xlsx` 与可选 `image_map.json`），执行 `make -f deploy/Makefile import-menu VPS_HOST=<VPS_IP> VPS_USER=<USER>`。

## 关键边界与常用命令

### 配置与运行边界

- **环境变量单向推送**：本机 `~/.config/3at/.env.prod` 为唯一真源，远端 `.env.prod` 视为只读产物，不要 SSH 上机手改。变更流程：编辑本机文件 → `diff-env` 核对差异与缺失字段 → `push-env`（备份旧文件并原子替换）→ 执行 `reload-env` 或 `redeploy`。
- **MySQL 密码不可直接 `reload-env`**：`MYSQL_ROOT_PASSWORD` 与 `MYSQL_PASSWORD` 仅在空数据卷首次初始化时生效，已有数据卷直接 `reload-env` 会导致 `backend` 认证失败。轮换密码须先在 MySQL 内执行 `ALTER USER`，再更新本机 `.env.prod`、`push-env` 并 `reload-env`。
- **前后端变量生效差异**：前端构建期变量（`VITE_STRIPE_PUB_KEY`、`VITE_GOOGLE_MAPS_API_KEY`、`STORE_NAME`、`VITE_IMAGE_BASE_URL`）写死在静态产物中，改动后必须 `redeploy`（同时改代码用 `deploy` / `release`）；后端运行时变量执行 `reload-env` 即可。
- **维护窗口保护**：`tunnel-stop` 停止 `cloudflared` 后，窗口内执行 `redeploy`、`reload-env`、`upgrade-app-images` 或 `rollback` 均不会拉起 `cloudflared`；全新冷启动时 `redeploy` 正常拉起全部 5 个服务。
- **Nginx 热重载**：修改 `deploy/nginx/default.conf` 后直接执行，自动同步并在 `web` 容器内校验热重载：

    ```bash
    make -f deploy/Makefile reload-nginx VPS_HOST=<VPS_IP> VPS_USER=<USER>
    ```

### 镜像升级边界

- `cloudflared` 在 `docker-compose.yml` 锁定了固定版本号，跨大版本升级须先修改版本号并同步代码，再执行 `upgrade-app-images`；怀疑构建缓存异常时加 `NO_CACHE=true`。
- `upgrade-db-images` 会先备份到 `backups/mysql-<时间戳>.sql.gz`；仅全新未初始化环境允许传 `SKIP_BACKUP=true`。

### 回滚与数据恢复

`rollback` 不动数据库与 `cloudflared`（`cloudflared` 回退须改 `docker-compose.yml` 版本号后重拉）：

```bash
# 查看当前与本地保留的历史版本
cat .last_release_tag
docker images 3at-backend --format '{{.Repository}}:{{.Tag}}\t{{.CreatedAt}}'
docker images 3at-frontend --format '{{.Repository}}:{{.Tag}}\t{{.CreatedAt}}'

# 秒级回滚应用
make -f deploy/Makefile rollback TAG=<目标tag> VPS_HOST=<VPS_IP> VPS_USER=<USER>
```

发生破坏性数据变更时，使用备份文件恢复 MySQL：

```bash
gunzip -c backups/mysql-<时间戳>.sql.gz | docker compose --env-file .env.prod exec -T mysql \
    sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -uroot "$MYSQL_DATABASE"'
```

### 菜单数据更新

远端更新需先上传文件再触发导入（支持覆盖 `MENU_FILE`、`IMAGE_MAP`、`STRICT`）：

```bash
scp data/menu.xlsx data/image_map.json <USER>@<VPS_IP>:/opt/3at/data/
make -f deploy/Makefile import-menu VPS_HOST=<VPS_IP> VPS_USER=<USER>
```
