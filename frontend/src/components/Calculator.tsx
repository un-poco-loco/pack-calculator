import { useState } from 'react';
import { api, CalculationResult, NoPackSizesError } from '../services/api';
import {
  CALC_TITLE,
  CALC_ORDER_LABEL,
  CALC_ORDER_PLACEHOLDER,
  CALC_ORDER_HINT,
  CALC_CUSTOM_LABEL,
  CALC_CUSTOM_PLACEHOLDER,
  CALC_BUTTON_IDLE,
  CALC_BUTTON_LOADING,
  ERR_EMPTY_ORDER,
  ERR_INVALID_NUMBER,
  ERR_NEGATIVE_ORDER,
  ERR_DECIMAL_ORDER,
  ERR_EMPTY_CUSTOM_SIZES,
  ERR_INVALID_PACK_SIZE,
  ERR_NO_CUSTOM_SIZES,
  ERR_CALC_FAILED,
  NO_PACK_SIZES_TITLE,
  NO_PACK_SIZES_PANEL,
} from '../constants';

interface CalculatorProps {
  onCalculate?: (result: CalculationResult) => void;
}

export default function Calculator({ onCalculate }: CalculatorProps) {
  const [orderAmount, setOrderAmount] = useState<string>('');
  const [useCustomSizes, setUseCustomSizes] = useState(false);
  const [customSizes, setCustomSizes] = useState<string>('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>('');
  const [noPackSizes, setNoPackSizes] = useState(false);

  const handleCalculate = async () => {
    if (!orderAmount.trim()) {
      setError(ERR_EMPTY_ORDER);
      return;
    }

    const numValue = parseFloat(orderAmount);

    if (isNaN(numValue)) {
      setError(ERR_INVALID_NUMBER);
      return;
    }

    if (numValue < 0) {
      setError(ERR_NEGATIVE_ORDER);
      return;
    }

    if (!Number.isInteger(numValue)) {
      const rounded = Math.ceil(numValue);
      setError(ERR_DECIMAL_ORDER(orderAmount, rounded));
      setOrderAmount(rounded.toString());
      return;
    }

    const amount = numValue;

    let packSizes: number[] | undefined;

    if (useCustomSizes) {
      if (!customSizes.trim()) {
        setError(ERR_EMPTY_CUSTOM_SIZES);
        return;
      }

      try {
        packSizes = customSizes
          .split(',')
          .map((s) => s.trim())
          .filter((s) => s !== '')
          .map((s) => {
            const num = parseInt(s, 10);
            if (isNaN(num) || num <= 0) {
              throw new Error(ERR_INVALID_PACK_SIZE(s));
            }
            return num;
          });

        if (packSizes.length === 0) {
          setError(ERR_NO_CUSTOM_SIZES);
          return;
        }
      } catch (err) {
        setError(err instanceof Error ? err.message : ERR_CALC_FAILED);
        return;
      }
    }

    try {
      setLoading(true);
      setError('');
      setNoPackSizes(false);
      const result = await api.calculate({ orderAmount: amount, packSizes });
      onCalculate?.(result);
    } catch (err) {
      if (err instanceof NoPackSizesError) {
        setNoPackSizes(true);
      } else {
        setError(err instanceof Error ? err.message : ERR_CALC_FAILED);
      }
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="card">
      <h2 className="section-title">{CALC_TITLE}</h2>

      {noPackSizes && (
        <div className="warning-banner">
          <span className="text-yellow-500 text-xl leading-none">⚠</span>
          <div>
            <p className="font-semibold">{NO_PACK_SIZES_TITLE}</p>
            <p className="text-sm mt-1">
              Add at least one pack size in the <strong>{NO_PACK_SIZES_PANEL}</strong> panel on the left, then try again.
            </p>
          </div>
        </div>
      )}

      {error && <div className="error-banner">{error}</div>}

      <div className="mb-4">
        <label htmlFor="orderAmount" className="block text-sm font-medium text-gray-700 mb-2">
          {CALC_ORDER_LABEL}
        </label>
        <input
          id="orderAmount"
          type="text"
          inputMode="numeric"
          value={orderAmount}
          onChange={(e) => setOrderAmount(e.target.value)}
          placeholder={CALC_ORDER_PLACEHOLDER}
          disabled={loading}
          className="form-input"
        />
        <p className="mt-1 text-xs text-gray-500">{CALC_ORDER_HINT}</p>
      </div>

      <div className="mb-4">
        <label className="flex items-center">
          <input
            type="checkbox"
            checked={useCustomSizes}
            onChange={(e) => setUseCustomSizes(e.target.checked)}
            disabled={loading}
            className="w-4 h-4 text-blue-600 border-gray-300 rounded focus:ring-blue-500"
          />
          <span className="ml-2 text-sm text-gray-700">{CALC_CUSTOM_LABEL}</span>
        </label>
      </div>

      {useCustomSizes && (
        <div className="mb-4">
          <label htmlFor="customSizes" className="block text-sm font-medium text-gray-700 mb-2">
            Custom Pack Sizes (comma-separated):
          </label>
          <input
            id="customSizes"
            type="text"
            value={customSizes}
            onChange={(e) => setCustomSizes(e.target.value)}
            placeholder={CALC_CUSTOM_PLACEHOLDER}
            disabled={loading}
            className="form-input"
          />
        </div>
      )}

      <button onClick={handleCalculate} disabled={loading} className="btn-primary w-full">
        {loading ? CALC_BUTTON_LOADING : CALC_BUTTON_IDLE}
      </button>
    </div>
  );
}
