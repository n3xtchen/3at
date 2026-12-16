import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { useMapsLibrary } from '@vis.gl/react-google-maps';
import type { ServiceType } from '../../types/api';

interface AddressFormProps {
  formik: any;
  serviceType?: ServiceType;
  showCustomerName?: boolean;
}

export default function AddressForm({
  formik,
  serviceType = 'delivery',
  showCustomerName = false,
}: AddressFormProps) {
  const [placeAutocomplete, setPlaceAutocomplete] =
    useState<google.maps.places.Autocomplete | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const places = useMapsLibrary('places');

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  useEffect(() => {
    if (!places || !inputRef.current || serviceType !== 'delivery') return;

    const options = {
      fields: ['geometry', 'name', 'formatted_address'],
    };

    setPlaceAutocomplete(new places.Autocomplete(inputRef.current, options));
  }, [places, serviceType]);

  useEffect(() => {
    if (!placeAutocomplete) return;

    placeAutocomplete.addListener('place_changed', () => {
      const place = placeAutocomplete.getPlace();
      if (place && place.formatted_address) {
        formik.setFieldValue('details', place.formatted_address);
      }
    });
  }, [placeAutocomplete]);

  const inputClass =
    'mt-1.5 w-full rounded-xl border border-[var(--border-warm)] bg-white px-3.5 py-2.5 text-sm text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:border-[var(--brand-primary)] focus:outline-none focus:ring-2 focus:ring-[var(--brand-primary)]/20';

  const isDelivery = serviceType === 'delivery';

  return (
    <div className="space-y-4">
      <div className={`grid grid-cols-1 gap-4 ${showCustomerName ? 'sm:grid-cols-2' : ''}`}>
        {showCustomerName && (
          <div>
            <label
              className="block text-sm font-medium text-[var(--text-primary)]"
              htmlFor="name"
            >
              Customer Name *
            </label>
            <input
              value={formik.values.name ?? ''}
              onChange={formik.handleChange}
              onBlur={formik.handleBlur}
              className={inputClass}
              type="text"
              name="name"
              id="name"
              placeholder="Full name for your order"
              autoComplete="name"
            />
            {formik.errors.name && formik.touched.name && (
              <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs font-medium text-rose-600">
                {formik.errors.name}
              </div>
            )}
          </div>
        )}

        <div>
          <label
            className="block text-sm font-medium text-[var(--text-primary)]"
            htmlFor="phone"
          >
            Mobile Phone (US 10-digit) *
          </label>
          <input
            value={formik.values.phone ?? ''}
            onChange={formik.handleChange}
            onBlur={formik.handleBlur}
            className={inputClass}
            type="tel"
            name="phone"
            id="phone"
            placeholder="(973) 555-0188"
            autoComplete="tel"
          />
          {formik.errors.phone && formik.touched.phone && (
            <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs font-medium text-rose-600">
              {formik.errors.phone}
            </div>
          )}
        </div>
      </div>

      {isDelivery && (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <div className="sm:col-span-2">
            <label
              className="block text-sm font-medium text-[var(--text-primary)]"
              htmlFor="details"
            >
              Address Details *
            </label>
            <input
              value={formik.values.details ?? ''}
              onChange={formik.handleChange}
              onBlur={formik.handleBlur}
              className={inputClass}
              type="text"
              name="details"
              id="details"
              placeholder="Street address, building, apartment"
              ref={inputRef}
              autoComplete="street-address"
            />
            {formik.errors.details && formik.touched.details && (
              <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs font-medium text-rose-600">
                {formik.errors.details}
              </div>
            )}
          </div>

          <div>
            <label
              className="block text-sm font-medium text-[var(--text-primary)]"
              htmlFor="city"
            >
              City *
            </label>
            <input
              value={formik.values.city ?? ''}
              onChange={formik.handleChange}
              onBlur={formik.handleBlur}
              className={inputClass}
              type="text"
              name="city"
              id="city"
              placeholder="New York, NY"
              autoComplete="address-level2"
            />
            {formik.errors.city && formik.touched.city && (
              <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs font-medium text-rose-600">
                {formik.errors.city}
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
