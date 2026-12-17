# syntax=docker/dockerfile:1

FROM node:22-alpine AS builder
WORKDIR /src

COPY package.json package-lock.json ./
RUN npm ci

COPY . .

ARG VITE_STRIPE_PUB_KEY=""
ARG VITE_GOOGLE_MAPS_API_KEY=""
ARG VITE_STORE_NAME="Online Ordering"
ARG VITE_IMAGE_BASE_URL=""

ENV VITE_STRIPE_PUB_KEY=${VITE_STRIPE_PUB_KEY} \
    VITE_GOOGLE_MAPS_API_KEY=${VITE_GOOGLE_MAPS_API_KEY} \
    VITE_STORE_NAME=${VITE_STORE_NAME} \
    VITE_IMAGE_BASE_URL=${VITE_IMAGE_BASE_URL}

RUN npm run build

FROM nginx:1.30-alpine
COPY --from=builder /src/build /usr/share/nginx/html
EXPOSE 8081
