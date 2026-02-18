import React, { useCallback, useRef, useState } from 'react';
import {
  View,
  Text,
  StyleSheet,
  TouchableOpacity,
  TextInput,
  ActivityIndicator,
  Linking,
  Platform,
  Image,
} from 'react-native';
import BottomSheet, { BottomSheetView } from '@gorhom/bottom-sheet';
import { feedbackApi } from '../services/api';
import { useAuth } from '../context/AuthContext';

type OnboardingStep = 'feedback-ask' | 'feedback-input' | 'store-review';

interface OnboardingBottomSheetProps {
  onComplete: () => void;
}

const OnboardingBottomSheet: React.FC<OnboardingBottomSheetProps> = ({ onComplete }) => {
  const bottomSheetRef = useRef<BottomSheet>(null);
  const [step, setStep] = useState<OnboardingStep>('feedback-ask');
  const [feedback, setFeedback] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const { markOnboardingComplete } = useAuth();

  const handleNotYet = useCallback(() => {
    setStep('feedback-input');
  }, []);

  const handleYesLovingIt = useCallback(() => {
    setStep('store-review');
  }, []);

  const handleSubmitFeedback = useCallback(async () => {
    if (!feedback.trim() || isSubmitting) return;

    setIsSubmitting(true);
    setError(null);

    try {
      await feedbackApi.submit(feedback.trim());
      // Feedback saved successfully - close onboarding
      await markOnboardingComplete();
      onComplete();
    } catch (err: any) {
      setError(err.response?.data?.message || 'Failed to submit feedback. Please try again.');
    } finally {
      setIsSubmitting(false);
    }
  }, [feedback, isSubmitting, markOnboardingComplete, onComplete]);

  const handleLeaveReview = useCallback(async () => {
    const storeUrl = Platform.select({
      ios: 'https://apps.apple.com/app/id123456789', // Replace with actual App Store ID
      android: 'https://play.google.com/store/apps/details?id=com.rizon.app', // Replace with actual package name
      default: '',
    });

    if (storeUrl) {
      await Linking.openURL(storeUrl);
    }

    await markOnboardingComplete();
    onComplete();
  }, [markOnboardingComplete, onComplete]);

  const handleSkipReview = useCallback(async () => {
    await markOnboardingComplete();
    onComplete();
  }, [markOnboardingComplete, onComplete]);

  const renderFeedbackAsk = () => (
    <View style={styles.content}>
      <View style={styles.logoContainer}>
        <View style={styles.logo}>
          <Text style={styles.logoText}>RIZON</Text>
        </View>
      </View>
      <Text style={styles.title}>Enjoying Rizon so far?</Text>
      <Text style={styles.subtitle}>
        Your feedback helps us build a better money experience.
      </Text>
      <View style={styles.buttonRow}>
        <TouchableOpacity style={styles.buttonOutline} onPress={handleNotYet}>
          <Text style={styles.buttonOutlineText}>Not yet</Text>
        </TouchableOpacity>
        <TouchableOpacity style={styles.buttonFilled} onPress={handleYesLovingIt}>
          <Text style={styles.buttonFilledText}>Yes, loving it</Text>
        </TouchableOpacity>
      </View>
    </View>
  );

  const renderFeedbackInput = () => (
    <View style={styles.content}>
      <Text style={styles.title}>Help us improve Rizon</Text>
      <Text style={styles.subtitle}>
        Tell us what didn't feel right, we read every message.
      </Text>
      <TextInput
        style={styles.textInput}
        placeholder="Type your feedback here..."
        placeholderTextColor="#999"
        multiline
        value={feedback}
        onChangeText={setFeedback}
        editable={!isSubmitting}
      />
      {error && <Text style={styles.errorText}>{error}</Text>}
      <TouchableOpacity
        style={[styles.buttonFilled, styles.fullWidth, isSubmitting && styles.buttonDisabled]}
        onPress={handleSubmitFeedback}
        disabled={isSubmitting || !feedback.trim()}
      >
        {isSubmitting ? (
          <ActivityIndicator color="#fff" />
        ) : (
          <Text style={styles.buttonFilledText}>Send feedback</Text>
        )}
      </TouchableOpacity>
    </View>
  );

  const renderStoreReview = () => (
    <View style={styles.content}>
      <View style={styles.iconContainer}>
        <View style={styles.storeIcon}>
          <Text style={styles.storeIconText}>★</Text>
        </View>
      </View>
      <Text style={styles.title}>Got a minute to help us grow?</Text>
      <Text style={styles.subtitle}>
        It takes less than a minute and helps us a lot.
      </Text>
      <TouchableOpacity
        style={[styles.buttonFilled, styles.fullWidth]}
        onPress={handleLeaveReview}
      >
        <Text style={styles.buttonFilledText}>Leave a review</Text>
      </TouchableOpacity>
      <TouchableOpacity style={styles.skipButton} onPress={handleSkipReview}>
        <Text style={styles.skipText}>Maybe later</Text>
      </TouchableOpacity>
    </View>
  );

  const renderContent = () => {
    switch (step) {
      case 'feedback-ask':
        return renderFeedbackAsk();
      case 'feedback-input':
        return renderFeedbackInput();
      case 'store-review':
        return renderStoreReview();
    }
  };

  return (
    <BottomSheet
      ref={bottomSheetRef}
      snapPoints={['50%']}
      enablePanDownToClose={false}
      handleIndicatorStyle={styles.handleIndicator}
    >
      <BottomSheetView style={styles.sheetContent}>
        {renderContent()}
      </BottomSheetView>
    </BottomSheet>
  );
};

const styles = StyleSheet.create({
  sheetContent: {
    flex: 1,
    paddingHorizontal: 24,
  },
  content: {
    alignItems: 'center',
    paddingTop: 16,
  },
  handleIndicator: {
    backgroundColor: '#DDD',
    width: 40,
  },
  logoContainer: {
    marginBottom: 20,
  },
  logo: {
    width: 80,
    height: 80,
    backgroundColor: '#FFEB3B',
    justifyContent: 'center',
    alignItems: 'center',
    borderRadius: 8,
  },
  logoText: {
    fontSize: 16,
    fontWeight: 'bold',
    color: '#000',
  },
  iconContainer: {
    marginBottom: 20,
  },
  storeIcon: {
    width: 80,
    height: 80,
    backgroundColor: '#1E88E5',
    justifyContent: 'center',
    alignItems: 'center',
    borderRadius: 16,
  },
  storeIconText: {
    fontSize: 40,
    color: '#fff',
  },
  title: {
    fontSize: 22,
    fontWeight: '600',
    color: '#000',
    textAlign: 'center',
    marginBottom: 8,
  },
  subtitle: {
    fontSize: 14,
    color: '#666',
    textAlign: 'center',
    marginBottom: 24,
    paddingHorizontal: 20,
  },
  buttonRow: {
    flexDirection: 'row',
    gap: 12,
  },
  buttonOutline: {
    flex: 1,
    paddingVertical: 14,
    paddingHorizontal: 24,
    borderRadius: 24,
    borderWidth: 1,
    borderColor: '#000',
    alignItems: 'center',
  },
  buttonOutlineText: {
    fontSize: 16,
    fontWeight: '500',
    color: '#000',
  },
  buttonFilled: {
    flex: 1,
    paddingVertical: 14,
    paddingHorizontal: 24,
    borderRadius: 24,
    backgroundColor: '#000',
    alignItems: 'center',
  },
  buttonFilledText: {
    fontSize: 16,
    fontWeight: '500',
    color: '#fff',
  },
  buttonDisabled: {
    backgroundColor: '#999',
  },
  fullWidth: {
    width: '100%',
  },
  textInput: {
    width: '100%',
    height: 100,
    borderWidth: 1,
    borderColor: '#DDD',
    borderRadius: 12,
    padding: 16,
    fontSize: 16,
    marginBottom: 16,
    textAlignVertical: 'top',
  },
  errorText: {
    color: '#D32F2F',
    fontSize: 14,
    marginBottom: 12,
    textAlign: 'center',
  },
  skipButton: {
    marginTop: 16,
    padding: 8,
  },
  skipText: {
    fontSize: 14,
    color: '#666',
  },
});

export default OnboardingBottomSheet;
