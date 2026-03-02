import { useState, useEffect } from 'react';
import { api } from '../services/api';
import {
  PACK_MANAGER_TITLE,
  PACK_MANAGER_CURRENT_LABEL,
  PACK_MANAGER_EMPTY,
  PACK_MANAGER_ADD_LABEL,
  PACK_MANAGER_ADD_PLACEHOLDER,
  PACK_MANAGER_ADD_BUTTON,
  PACK_MANAGER_RESET_BUTTON,
  PACK_MANAGER_DEFAULT_SIZES,
  ERR_INVALID_SIZE,
  ERR_DUPLICATE_SIZE,
  ERR_DECIMAL_SIZE,
  RESET_DIALOG_TITLE,
  RESET_DIALOG_BODY,
  RESET_CANCEL,
  RESET_CONFIRM,
} from '../constants';

interface PackSizeManagerProps {
  onPackSizesChange?: () => void;
}

export default function PackSizeManager({ onPackSizesChange }: PackSizeManagerProps) {
  const [packSizes, setPackSizes] = useState<number[]>([]);
  const [newSize, setNewSize] = useState<string>('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string>('');
  const [showResetConfirm, setShowResetConfirm] = useState(false);

  useEffect(() => {
    loadPackSizes();
  }, []);

  const loadPackSizes = async () => {
    try {
      setLoading(true);
      setError('');
      const sizes = await api.getPackSizes();
      setPackSizes(sizes);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load pack sizes');
    } finally {
      setLoading(false);
    }
  };

  const handleAddSize = async () => {
    if (!newSize.trim()) {
      setError(ERR_INVALID_SIZE);
      return;
    }

    const parsed = parseFloat(newSize);

    if (isNaN(parsed) || parsed <= 0) {
      setError(ERR_INVALID_SIZE);
      return;
    }

    if (!Number.isInteger(parsed)) {
      const rounded = Math.ceil(parsed);
      setError(ERR_DECIMAL_SIZE(newSize, rounded));
      setNewSize(rounded.toString());
      return;
    }

    const size = parsed;

    if (packSizes.includes(size)) {
      setError(ERR_DUPLICATE_SIZE);
      return;
    }

    try {
      setLoading(true);
      setError('');
      await api.addPackSize(size);
      setNewSize('');
      await loadPackSizes();
      onPackSizesChange?.();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to add pack size');
    } finally {
      setLoading(false);
    }
  };

  const handleDeleteSize = async (size: number) => {
    try {
      setLoading(true);
      setError('');
      await api.deletePackSize(size);
      await loadPackSizes();
      onPackSizesChange?.();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete pack size');
    } finally {
      setLoading(false);
    }
  };

  const handleResetConfirm = async () => {
    setShowResetConfirm(false);
    try {
      setLoading(true);
      setError('');
      await api.resetPackSizes();
      await loadPackSizes();
      onPackSizesChange?.();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to reset pack sizes');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="card">
      <h2 className="section-title">{PACK_MANAGER_TITLE}</h2>

      {error && <div className="error-banner">{error}</div>}

      <div className="mb-4">
        <label className="block text-sm font-medium text-gray-700 mb-2">
          {PACK_MANAGER_CURRENT_LABEL}
        </label>
        <div className="flex flex-wrap gap-2">
          {packSizes.length === 0 ? (
            <span className="text-gray-500 italic">{PACK_MANAGER_EMPTY}</span>
          ) : (
            packSizes.map((size) => (
              <span key={size} className="pack-tag">
                {size}
                <button
                  onClick={() => handleDeleteSize(size)}
                  disabled={loading}
                  className="ml-2 text-blue-600 hover:text-blue-800 focus:outline-none disabled:opacity-50"
                  aria-label={`Remove pack size ${size}`}
                >
                  ×
                </button>
              </span>
            ))
          )}
        </div>
      </div>

      <div className="mb-4">
        <label htmlFor="newSize" className="block text-sm font-medium text-gray-700 mb-2">
          {PACK_MANAGER_ADD_LABEL}
        </label>
        <div className="flex gap-2">
          <input
            id="newSize"
            type="text"
            inputMode="numeric"
            value={newSize}
            onChange={(e) => setNewSize(e.target.value)}
            onKeyPress={(e) => e.key === 'Enter' && handleAddSize()}
            placeholder={PACK_MANAGER_ADD_PLACEHOLDER}
            disabled={loading}
            className="form-input flex-1"
          />
          <button onClick={handleAddSize} disabled={loading} className="btn-add">
            {PACK_MANAGER_ADD_BUTTON}
          </button>
        </div>
      </div>

      <div>
        <button
          onClick={() => setShowResetConfirm(true)}
          disabled={loading}
          className="btn-neutral"
        >
          {PACK_MANAGER_RESET_BUTTON}
        </button>
      </div>

      {showResetConfirm && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
          <div className="card max-w-md mx-4 shadow-xl">
            <h3 className="text-lg font-semibold mb-2 text-gray-900">{RESET_DIALOG_TITLE}</h3>
            <p className="text-gray-600 mb-4">
              {RESET_DIALOG_BODY}
              <span className="font-medium"> {PACK_MANAGER_DEFAULT_SIZES}</span>
            </p>
            <div className="flex gap-3 justify-end">
              <button onClick={() => setShowResetConfirm(false)} className="btn-cancel">
                {RESET_CANCEL}
              </button>
              <button onClick={handleResetConfirm} className="btn-confirm">
                {RESET_CONFIRM}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
