import React, { useEffect, useState, useCallback } from 'react';
import { StatusBar } from 'expo-status-bar';
import { StyleSheet, View, ActivityIndicator } from 'react-native';
import { GestureHandlerRootView } from 'react-native-gesture-handler';
import * as Linking from 'expo-linking';
import { AuthProvider, useAuth } from './src/context/AuthContext';
import LoginScreen from './src/screens/LoginScreen';
import HomeScreen from './src/screens/HomeScreen';
import OnboardingBottomSheet from './src/components/OnboardingBottomSheet';

const AppContent: React.FC = () => {
  const { isLoading, isAuthenticated, shouldShowOnboarding, login, markOnboardingComplete } = useAuth();
  const [showOnboarding, setShowOnboarding] = useState(false);

  // Handle deep links
  const handleDeepLink = useCallback(async (url: string) => {
    const { queryParams } = Linking.parse(url);
    if (queryParams?.token && typeof queryParams.token === 'string') {
      try {
        await login(queryParams.token);
      } catch (error) {
        console.error('Deep link login failed:', error);
      }
    }
  }, [login]);

  // Listen for deep links
  useEffect(() => {
    Linking.getInitialURL().then((url) => {
      if (url) {
        handleDeepLink(url);
      }
    });

    const subscription = Linking.addEventListener('url', (event) => {
      handleDeepLink(event.url);
    });

    return () => {
      subscription.remove();
    };
  }, [handleDeepLink]);

  useEffect(() => {
    if (isAuthenticated && shouldShowOnboarding) {
      setShowOnboarding(true);
    }
  }, [isAuthenticated, shouldShowOnboarding]);

  const handleOnboardingComplete = useCallback(async () => {
    await markOnboardingComplete();
    setShowOnboarding(false);
  }, [markOnboardingComplete]);

  if (isLoading) {
    return (
      <View style={styles.loadingContainer}>
        <ActivityIndicator size="large" color="#000" />
      </View>
    );
  }

  if (!isAuthenticated) {
    return <LoginScreen onLinkSent={() => {}} />;
  }

  return (
    <View style={styles.container}>
      <HomeScreen />
      {showOnboarding && (
        <View style={styles.overlay}>
          <OnboardingBottomSheet onComplete={handleOnboardingComplete} />
        </View>
      )}
    </View>
  );
};

export default function App() {
  return (
    <GestureHandlerRootView style={styles.container}>
      <AuthProvider>
        <AppContent />
        <StatusBar style="auto" />
      </AuthProvider>
    </GestureHandlerRootView>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#fff',
  },
  loadingContainer: {
    flex: 1,
    backgroundColor: '#fff',
    alignItems: 'center',
    justifyContent: 'center',
  },
  overlay: {
    ...StyleSheet.absoluteFillObject,
    backgroundColor: 'rgba(0, 0, 0, 0.5)',
    justifyContent: 'flex-end',
  },
});
