import React, { createContext, useContext, useState, useEffect, useCallback } from 'react';
import * as SecureStore from 'expo-secure-store';
import AsyncStorage from '@react-native-async-storage/async-storage';
import { authApi, AuthResponse } from '../services/api';

interface User {
  id: number;
  email: string;
  onboarding_complete: boolean;
}

interface AuthContextType {
  user: User | null;
  isLoading: boolean;
  isAuthenticated: boolean;
  shouldShowOnboarding: boolean;
  login: (token: string) => Promise<void>;
  logout: () => Promise<void>;
  markOnboardingComplete: () => Promise<void>;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

const ONBOARDING_KEY_PREFIX = 'onboarding_shown_';

export const AuthProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [user, setUser] = useState<User | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [shouldShowOnboarding, setShouldShowOnboarding] = useState(false);

  const checkOnboardingStatus = useCallback(async (userId: number): Promise<boolean> => {
    const key = `${ONBOARDING_KEY_PREFIX}${userId}`;
    const shown = await AsyncStorage.getItem(key);
    return shown !== 'true';
  }, []);

  const loadUser = useCallback(async () => {
    try {
      const token = await SecureStore.getItemAsync('auth_token');
      const userJson = await SecureStore.getItemAsync('user');

      if (token && userJson) {
        const savedUser = JSON.parse(userJson) as User;
        setUser(savedUser);

        // Check if we should show onboarding for this user
        const showOnboarding = await checkOnboardingStatus(savedUser.id);
        setShouldShowOnboarding(showOnboarding && !savedUser.onboarding_complete);
      }
    } catch (error) {
      console.error('Failed to load user:', error);
    } finally {
      setIsLoading(false);
    }
  }, [checkOnboardingStatus]);

  useEffect(() => {
    loadUser();
  }, [loadUser]);

  const login = async (token: string) => {
    try {
      const response = await authApi.verifyToken(token);

      if (response.success && response.data) {
        await SecureStore.setItemAsync('auth_token', response.data.token);
        await SecureStore.setItemAsync('user', JSON.stringify(response.data.user));

        setUser(response.data.user);

        // Check if we should show onboarding
        const showOnboarding = await checkOnboardingStatus(response.data.user.id);
        setShouldShowOnboarding(showOnboarding && !response.data.user.onboarding_complete);
      }
    } catch (error) {
      console.error('Login failed:', error);
      throw error;
    }
  };

  const logout = async () => {
    await SecureStore.deleteItemAsync('auth_token');
    await SecureStore.deleteItemAsync('user');
    setUser(null);
    setShouldShowOnboarding(false);
  };

  const markOnboardingComplete = async () => {
    if (user) {
      const key = `${ONBOARDING_KEY_PREFIX}${user.id}`;
      await AsyncStorage.setItem(key, 'true');
      setShouldShowOnboarding(false);
    }
  };

  return (
    <AuthContext.Provider
      value={{
        user,
        isLoading,
        isAuthenticated: !!user,
        shouldShowOnboarding,
        login,
        logout,
        markOnboardingComplete,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};
