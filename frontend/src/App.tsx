import { useState } from 'react';
import PackSizeManager from './components/PackSizeManager';
import Calculator from './components/Calculator';
import ResultsDisplay from './components/ResultsDisplay';
import { CalculationResult } from './services/api';
import { APP_TITLE, APP_SUBTITLE, APP_CONTEXT } from './constants';

function App() {
  const [result, setResult] = useState<CalculationResult | null>(null);

  return (
    <div className="min-h-screen bg-gray-100 py-8 px-4">
      <div className="max-w-7xl mx-auto">
        <header className="text-center mb-8">
          <h1 className="text-4xl font-bold text-gray-900 mb-2">{APP_TITLE}</h1>
          <p className="text-lg text-gray-600">{APP_SUBTITLE}</p>
          <p className="text-sm text-gray-500 mt-2">{APP_CONTEXT}</p>
        </header>

        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
          <PackSizeManager onPackSizesChange={() => setResult(null)} />
          <Calculator onCalculate={(r) => setResult(r)} />
        </div>

        <ResultsDisplay result={result} />
      </div>
    </div>
  );
}

export default App;
