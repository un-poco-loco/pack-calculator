import axios from 'axios';
import { ERROR_CODE_NO_PACK_SIZES, API_ENDPOINTS } from '../constants';

const API_BASE_URL = import.meta.env.PROD ? '/api' : 'http://localhost:8080/api';

interface CalculationRequest {
  orderAmount: number;
  packSizes?: number[];
}

export interface CalculationResult {
  orderAmount: number;
  totalItems: number;
  totalPacks: number;
  packs: Record<number, number>;
}

export interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: string;
  errorCode?: string;
}

export class NoPackSizesError extends Error {
  constructor() {
    super('no active pack sizes configured');
    this.name = 'NoPackSizesError';
  }
}

class ApiService {
  private client = axios.create({
    baseURL: API_BASE_URL,
    headers: {
      'Content-Type': 'application/json',
    },
  });

  async calculate(request: CalculationRequest): Promise<CalculationResult> {
    try {
      const response = await this.client.post<ApiResponse<CalculationResult>>(
        API_ENDPOINTS.CALCULATE,
        request
      );
      if (!response.data.success || !response.data.data) {
        throw new Error(response.data.error || 'Calculation failed');
      }
      return response.data.data;
    } catch (err: unknown) {
      if (axios.isAxiosError(err) && err.response?.data?.errorCode === ERROR_CODE_NO_PACK_SIZES) {
        throw new NoPackSizesError();
      }
      throw err;
    }
  }

  async getPackSizes(): Promise<number[]> {
    const response = await this.client.get<ApiResponse<number[]>>(API_ENDPOINTS.PACK_SIZES);
    if (!response.data.success || !response.data.data) {
      throw new Error(response.data.error || 'Failed to fetch pack sizes');
    }
    return response.data.data;
  }

  async addPackSize(size: number): Promise<void> {
    const response = await this.client.post<ApiResponse<void>>(API_ENDPOINTS.PACK_SIZES, { size });
    if (!response.data.success) {
      throw new Error(response.data.error || 'Failed to add pack size');
    }
  }

  async deletePackSize(size: number): Promise<void> {
    const response = await this.client.delete<ApiResponse<void>>(
      `${API_ENDPOINTS.PACK_SIZES}/${size}`
    );
    if (!response.data.success) {
      throw new Error(response.data.error || 'Failed to delete pack size');
    }
  }

  async resetPackSizes(): Promise<void> {
    const response = await this.client.post<ApiResponse<void>>(API_ENDPOINTS.PACK_SIZES_RESET);
    if (!response.data.success) {
      throw new Error(response.data.error || 'Failed to reset pack sizes');
    }
  }
}

export const api = new ApiService();
