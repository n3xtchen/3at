import { FormEvent, useState } from 'react';
import { PaymentElement, useStripe, useElements } from '@stripe/react-stripe-js';
import type { StripePaymentElementOptions } from '@stripe/stripe-js';
import toast from 'react-hot-toast';

export interface OnlinePayFormProps {
  orderId: number;
  onCancel?: () => void;
  isCanceling?: boolean;
}

export default function OnlinePayForm({
  orderId,
  onCancel,
  isCanceling,
}: OnlinePayFormProps) {
  const [isLoading, setIsLoading] = useState(false);

  const stripe = useStripe();
  const elements = useElements();

  const paymentElementOptions: StripePaymentElementOptions = {
    layout: 'accordion',
  };

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!stripe || !elements) {
      return;
    }

    setIsLoading(true);

    const { error } = await stripe.confirmPayment({
      elements,
      confirmParams: {
        return_url: `${window.location.protocol}//${window.location.host}/#/orderdetails/${orderId}`,
      },
    });

    if (error) {
      if (error.type === 'card_error' || error.type === 'validation_error') {
        toast.error(error.message || 'Invalid payment details');
      } else {
        toast.error('An error occurred while processing payment');
      }
      setIsLoading(false);
    }
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      <div>
        <label className="mb-2 block text-sm font-medium text-slate-700" htmlFor="payment">
          Payment Details
        </label>
        <div className="rounded-xl border border-slate-200 bg-slate-50 p-3">
          <PaymentElement id="payment" options={paymentElementOptions} />
        </div>
      </div>

      {isLoading ? (
        <button
          type="button"
          disabled
          className="w-full rounded-xl bg-emerald-600 py-3 text-sm font-semibold text-white opacity-70"
          id="payment-submit"
        >
          <i className="fas fa-spinner fa-spin" />
        </button>
      ) : (
        <>
          <button
            disabled={!stripe || !elements || isCanceling}
            type="submit"
            className="w-full rounded-xl bg-emerald-600 py-3 text-sm font-semibold text-white transition hover:bg-emerald-700 disabled:cursor-not-allowed disabled:opacity-50"
          >
            Pay Now
          </button>
          {(!stripe || !elements) && (
            <p className="text-center text-xs text-slate-500">
              Loading Stripe payment form. Please ensure your browser can reach js.stripe.com…
            </p>
          )}
        </>
      )}

      {onCancel && (
        <button
          type="button"
          disabled={isLoading || isCanceling}
          onClick={onCancel}
          className="w-full rounded-xl border border-slate-200 bg-white py-2.5 text-sm font-semibold text-slate-700 transition hover:bg-slate-50 disabled:opacity-50"
        >
          {isCanceling ? 'Canceling...' : 'Cancel Payment'}
        </button>
      )}
    </form>
  );
}
