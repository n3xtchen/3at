import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { useMapsLibrary } from '@vis.gl/react-google-maps';

export default function AddressForm({ formik }: { formik: any }) {
  const [placeAutocomplete, setPlaceAutocomplete] =
    useState<google.maps.places.Autocomplete | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const places = useMapsLibrary('places');

  useLayoutEffect(() => {
    document.documentElement.scrollTop = 0;
  }, []);

  useEffect(() => {
    if (!places || !inputRef.current) return;

    const options = {
      fields: ['geometry', 'name', 'formatted_address'],
    };

    setPlaceAutocomplete(new places.Autocomplete(inputRef.current, options));
  }, [places]);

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
    'mt-1.5 w-full rounded-xl border border-slate-200 bg-white px-3.5 py-2.5 text-sm text-slate-900 placeholder:text-slate-400 focus:border-emerald-500 focus:outline-none focus:ring-2 focus:ring-emerald-500/20';

  return (
    <div className="space-y-4">
      <div>
        <label className="block text-sm font-medium text-slate-700" htmlFor="details">
          Address Details :
        </label>
        <input
          value={formik.values.details}
          onChange={formik.handleChange}
          onBlur={formik.handleBlur}
          className={inputClass}
          type="text"
          name="details"
          id="details"
          placeholder="Street address, building, apartment"
          ref={inputRef}
        />
        {formik.errors.details && formik.touched.details && (
          <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs font-medium text-rose-600">
            {formik.errors.details}
          </div>
        )}
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div>
          <label className="block text-sm font-medium text-slate-700" htmlFor="phone">
            Phone :
          </label>
          <input
            value={formik.values.phone}
            onChange={formik.handleChange}
            onBlur={formik.handleBlur}
            className={inputClass}
            type="text"
            name="phone"
            id="phone"
            placeholder="11-digit phone number"
          />
          {formik.errors.phone && formik.touched.phone && (
            <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs font-medium text-rose-600">
              {formik.errors.phone}
            </div>
          )}
        </div>

        <div>
          <label className="block text-sm font-medium text-slate-700" htmlFor="city">
            city :
          </label>
          <input
            value={formik.values.city}
            onChange={formik.handleChange}
            onBlur={formik.handleBlur}
            className={inputClass}
            type="text"
            name="city"
            id="city"
            placeholder="City"
          />
          {formik.errors.city && formik.touched.city && (
            <div className="mt-1.5 rounded-lg bg-rose-50 px-3 py-1.5 text-xs font-medium text-rose-600">
              {formik.errors.city}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
