import { Platform } from 'react-native';

export const API_URL = (
  process.env.EXPO_PUBLIC_API_URL ||
  (Platform.OS === 'android' ? 'http://10.0.2.2:8080' : 'http://localhost:8080')
).replace(/\/+$/, '');

export async function checkConnection(): Promise<void> {
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 5000);

  try {
    const response = await fetch(`${API_URL}/health/ready`, {
      signal: controller.signal,
    });

    if (!response.ok) {
      throw new Error(
        response.status === 503
          ? 'The API is running, but PostgreSQL is unavailable.'
          : `The API returned HTTP ${response.status}.`,
      );
    }

    const result = await response.json();
    if (result.status !== 'ok' || result.database !== 'connected') {
      throw new Error('The API returned an unexpected health response.');
    }
  } finally {
    clearTimeout(timeout);
  }
}
