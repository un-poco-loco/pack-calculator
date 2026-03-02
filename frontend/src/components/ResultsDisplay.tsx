import { CalculationResult } from '../services/api';
import {
  RESULTS_TITLE,
  RESULTS_EMPTY,
  RESULTS_BREAKDOWN,
  RESULTS_COL_SIZE,
  RESULTS_COL_QTY,
  RESULTS_COL_SUBTOTAL,
  RESULTS_STAT_ORDER,
  RESULTS_STAT_ITEMS,
  RESULTS_STAT_PACKS,
} from '../constants';

interface ResultsDisplayProps {
  result: CalculationResult | null;
}

export default function ResultsDisplay({ result }: ResultsDisplayProps) {
  if (!result) {
    return (
      <div className="card text-center text-gray-500">{RESULTS_EMPTY}</div>
    );
  }

  const packEntries = Object.entries(result.packs).sort(
    ([a], [b]) => parseInt(a) - parseInt(b)
  );

  return (
    <div className="card">
      <h2 className="section-title">{RESULTS_TITLE}</h2>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
        <div className="bg-blue-50 p-4 rounded-lg">
          <div className="text-sm text-blue-600 font-medium">{RESULTS_STAT_ORDER}</div>
          <div className="text-2xl font-bold text-blue-900">{result.orderAmount.toLocaleString()}</div>
        </div>
        <div className="bg-green-50 p-4 rounded-lg">
          <div className="text-sm text-green-600 font-medium">{RESULTS_STAT_ITEMS}</div>
          <div className="text-2xl font-bold text-green-900">{result.totalItems.toLocaleString()}</div>
        </div>
        <div className="bg-orange-50 p-4 rounded-lg">
          <div className="text-sm text-orange-600 font-medium">{RESULTS_STAT_PACKS}</div>
          <div className="text-2xl font-bold text-orange-900">{result.totalPacks.toLocaleString()}</div>
        </div>
      </div>

      <div>
        <h3 className="text-lg font-semibold mb-3 text-gray-700">{RESULTS_BREAKDOWN}</h3>
        <div className="overflow-x-auto">
          <table className="min-w-full divide-y divide-gray-200">
            <thead className="bg-gray-50">
              <tr>
                <th className="table-th">{RESULTS_COL_SIZE}</th>
                <th className="table-th">{RESULTS_COL_QTY}</th>
                <th className="table-th">{RESULTS_COL_SUBTOTAL}</th>
              </tr>
            </thead>
            <tbody className="bg-white divide-y divide-gray-200">
              {packEntries.map(([size, quantity]) => (
                <tr key={size} className="hover:bg-gray-50">
                  <td className="table-td font-medium text-gray-900">
                    {parseInt(size).toLocaleString()}
                  </td>
                  <td className="table-td text-gray-700">{quantity.toLocaleString()}</td>
                  <td className="table-td text-gray-700">
                    {(parseInt(size) * quantity).toLocaleString()}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
