// App
export const APP_TITLE = 'Pack Calculator';
export const APP_SUBTITLE = 'Optimize pack combinations for order fulfillment';
export const APP_CONTEXT = 'Gymshark Technical Assessment';

// Calculator
export const CALC_TITLE = 'Calculate Optimal Packs';
export const CALC_ORDER_LABEL = 'Order Amount:';
export const CALC_ORDER_PLACEHOLDER = 'Enter order amount (whole numbers only)';
export const CALC_ORDER_HINT = 'Enter whole numbers only (e.g., 251, 1000, 12001)';
export const CALC_CUSTOM_LABEL = 'Use custom pack sizes';
export const CALC_CUSTOM_PLACEHOLDER = 'e.g., 250, 500, 1000';
export const CALC_BUTTON_IDLE = 'Calculate';
export const CALC_BUTTON_LOADING = 'Calculating...';

export const ERR_EMPTY_ORDER = 'Please enter an order amount';
export const ERR_INVALID_NUMBER = 'Please enter a valid number';
export const ERR_NEGATIVE_ORDER = 'Order amount cannot be negative';
export const ERR_DECIMAL_ORDER = (value: string, rounded: number) =>
  `Decimal amounts are not allowed. "${value}" will be rounded up to ${rounded}. Click Calculate again to proceed.`;
export const ERR_EMPTY_CUSTOM_SIZES = 'Please enter custom pack sizes';
export const ERR_INVALID_PACK_SIZE = (s: string) => `Invalid pack size: ${s}`;
export const ERR_NO_CUSTOM_SIZES = 'Please enter at least one pack size';
export const ERR_CALC_FAILED = 'Calculation failed';

export const NO_PACK_SIZES_TITLE = 'No pack sizes configured';
export const NO_PACK_SIZES_PANEL = 'Pack Size Configuration';

// Pack Size Manager
export const PACK_MANAGER_TITLE = 'Pack Size Configuration';
export const PACK_MANAGER_CURRENT_LABEL = 'Current Pack Sizes:';
export const PACK_MANAGER_EMPTY = 'No pack sizes configured';
export const PACK_MANAGER_ADD_LABEL = 'Add New Pack Size:';
export const PACK_MANAGER_ADD_PLACEHOLDER = 'Enter pack size';
export const PACK_MANAGER_ADD_BUTTON = 'Add';
export const PACK_MANAGER_RESET_BUTTON = 'Reset to Defaults';
export const PACK_MANAGER_DEFAULT_SIZES = '250, 500, 1000, 2000, 5000';

export const ERR_INVALID_SIZE = 'Please enter a valid positive number';
export const ERR_DUPLICATE_SIZE = 'Pack size already exists';
export const ERR_DECIMAL_SIZE = (value: string, rounded: number) =>
  `Decimal sizes are not allowed. "${value}" will be rounded up to ${rounded}. Click Add again to proceed.`;

export const RESET_DIALOG_TITLE = 'Reset to Defaults?';
export const RESET_DIALOG_BODY = 'This will replace all current pack sizes with the defaults:';
export const RESET_CANCEL = 'Cancel';
export const RESET_CONFIRM = 'Reset';

// Results
export const RESULTS_TITLE = 'Calculation Results';
export const RESULTS_EMPTY = 'Enter an order amount and click Calculate to see results';
export const RESULTS_BREAKDOWN = 'Pack Breakdown:';
export const RESULTS_COL_SIZE = 'Pack Size';
export const RESULTS_COL_QTY = 'Quantity';
export const RESULTS_COL_SUBTOTAL = 'Subtotal Items';
export const RESULTS_STAT_ORDER = 'Order Amount';
export const RESULTS_STAT_ITEMS = 'Total Items';
export const RESULTS_STAT_PACKS = 'Total Packs';

// API
export const ERROR_CODE_NO_PACK_SIZES = 'NO_PACK_SIZES';
export const API_ENDPOINTS = {
  CALCULATE: '/calculate',
  PACK_SIZES: '/pack-sizes',
  PACK_SIZES_RESET: '/pack-sizes/reset',
} as const;
