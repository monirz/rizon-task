import axios from 'axios';
import * as SecureStore from 'expo-secure-store';
import Constants from 'expo-constants';

// For development: hardcode your local IP here
const DEV_API_IP = '192.168.1.104';

const getApiUrl = () => {
  if (!__DEV__) {
    return 'https://api.rizon.app';
  }

  // Try to get from Expo config first
  const debuggerHost = Constants.expoConfig?.hostUri?.split(':')[0];
  const host = debuggerHost || DEV_API_IP;

  console.log('API connecting to:', `http://${host}:8080`);
  return `http://${host}:8080`;
};

const API_URL = getApiUrl();

const api = axios.create({
  baseURL: `${API_URL}/api/v1`,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Add auth token to requests
api.interceptors.request.use(async (config) => {
  const token = await SecureStore.getItemAsync('auth_token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

export interface AuthResponse {
  success: boolean;
  message: string;
  data: {
    token: string;
    user: {
      id: number;
      email: string;
      onboarding_complete: boolean;
    };
  };
}

export interface RequestLinkResponse {
  success: boolean;
  message: string;
  data: {
    message: string;
    debug_token?: string; // Only in dev
  };
}

export const authApi = {
  requestLink: async (email: string): Promise<RequestLinkResponse> => {
    const response = await api.post('/auth/request-link', { email });
    return response.data;
  },

  verifyToken: async (token: string): Promise<AuthResponse> => {
    const response = await api.post('/auth/verify', { token });
    return response.data;
  },
};

export const feedbackApi = {
  submit: async (content: string) => {
    const response = await api.post('/feedback', { content });
    return response.data;
  },
};

export const userApi = {
  getCurrentUser: async () => {
    const response = await api.get('/user/me');
    return response.data;
  },
};

export default api;
