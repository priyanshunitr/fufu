import { useState } from 'react';
import { ActivityIndicator, Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';
import { API_URL, checkConnection } from '../lib/api';

type Connection = 'idle' | 'checking' | 'connected' | 'error';

export function WelcomeScreen() {
  const [connection, setConnection] = useState<Connection>('idle');
  const [error, setError] = useState('');

  async function handleCheck() {
    setConnection('checking');
    setError('');
    try {
      await checkConnection();
      setConnection('connected');
    } catch (err) {
      setConnection('error');
      setError(err instanceof Error ? err.message : 'Could not reach the API.');
    }
  }

  return (
    <SafeAreaView style={styles.safeArea}>
      <ScrollView contentContainerStyle={styles.scroll}>
        <View style={styles.page}>
          <View style={styles.header}>
            <Text style={styles.wordmark}>fufu<Text style={styles.accent}>.</Text></Text>
            <View style={styles.campusBadge}><Text style={styles.campus}>NIT ROURKELA</Text></View>
          </View>

          <View style={styles.hero}>
            <View style={styles.artwork} accessibilityElementsHidden importantForAccessibility="no-hide-descendants">
              <View style={[styles.orbit, styles.orbitOne]} />
              <View style={[styles.orbit, styles.orbitTwo]} />
              <View style={[styles.face, styles.faceOne]}><Text style={styles.faceText}>:)</Text></View>
              <View style={[styles.face, styles.faceTwo]}><Text style={styles.faceText}>:)</Text></View>
              <View style={styles.spark}><Text style={styles.sparkText}>✦</Text></View>
            </View>
            <Text style={styles.eyebrow}>SAME CAMPUS. NEW CONNECTIONS.</Text>
            <Text style={styles.title}>A little spark.{'\n'}A lot in common.</Text>
            <Text style={styles.description}>
              For the person you haven’t met yet, and the stories you’ll share when you do.
            </Text>
          </View>

          <View style={styles.note}>
            <View style={styles.dot} />
            <View style={styles.noteCopy}>
              <Text style={styles.noteTitle}>Something closer is taking shape.</Text>
              <Text style={styles.noteText}>An independent dating app for NIT Rourkela. This is our starting point.</Text>
            </View>
          </View>

          {__DEV__ && (
            <View style={styles.devPanel}>
              <Text style={styles.devLabel}>DEVELOPMENT CONNECTION</Text>
              <Text style={styles.devUrl} selectable>{API_URL}</Text>
              <Pressable
                accessibilityRole="button"
                accessibilityLabel="Check API and PostgreSQL connection"
                accessibilityState={{ disabled: connection === 'checking', busy: connection === 'checking' }}
                disabled={connection === 'checking'}
                onPress={handleCheck}
                style={({ pressed }) => [styles.button, (pressed || connection === 'checking') && styles.buttonPressed]}
              >
                {connection === 'checking' && <ActivityIndicator color="#FFFFFF" size="small" />}
                <Text style={styles.buttonText}>
                  {connection === 'checking' ? 'Checking…' : 'Check connection'}
                </Text>
                {connection !== 'checking' && <Text style={styles.buttonText}>↗</Text>}
              </Pressable>
              <Text accessibilityLiveRegion="polite" style={[styles.connectionText, connection === 'error' && styles.error]}>
                {connection === 'connected'
                  ? 'Connected · Go API + PostgreSQL'
                  : connection === 'error'
                    ? `${error} Check the server and API URL.`
                    : connection === 'checking'
                      ? 'Reaching the API and database…'
                      : 'Start the backend, then check the connection.'}
              </Text>
            </View>
          )}
          <Text style={styles.footer}>MADE FOR THE CONNECTION, BEFORE THE MATCH.</Text>
        </View>
      </ScrollView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safeArea: { flex: 1, backgroundColor: '#FCF8F1' },
  scroll: { flexGrow: 1, alignItems: 'center' },
  page: { width: '100%', maxWidth: 520, paddingHorizontal: 28, paddingTop: 20, paddingBottom: 28 },
  header: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' },
  wordmark: { fontSize: 38, fontWeight: '900', letterSpacing: -2, color: '#253F35' },
  accent: { color: '#C34D38' },
  campusBadge: { borderWidth: 1, borderColor: '#D9DFD3', borderRadius: 30, paddingHorizontal: 13, paddingVertical: 8 },
  campus: { color: '#3C5748', fontSize: 10, fontWeight: '700', letterSpacing: 1.4 },
  hero: { paddingTop: 30, paddingBottom: 28 },
  artwork: { height: 175, alignSelf: 'center', width: 240, marginBottom: 28 },
  orbit: { position: 'absolute', width: 212, height: 132, borderRadius: 100, borderWidth: 1, borderColor: '#E3D7C5', top: 20, left: 14 },
  orbitOne: { transform: [{ rotate: '-25deg' }] },
  orbitTwo: { transform: [{ rotate: '30deg' }] },
  face: { width: 100, height: 120, borderRadius: 36, position: 'absolute', alignItems: 'center', justifyContent: 'center' },
  faceOne: { backgroundColor: '#CED9A8', top: 14, left: 20, transform: [{ rotate: '-14deg' }] },
  faceTwo: { backgroundColor: '#F1AD8F', top: 40, left: 118, transform: [{ rotate: '14deg' }] },
  faceText: { color: '#253F35', fontSize: 43, fontWeight: '500', transform: [{ rotate: '90deg' }] },
  spark: { position: 'absolute', top: 3, right: 14 },
  sparkText: { fontSize: 34, color: '#C34D38' },
  eyebrow: { color: '#9B4B36', fontSize: 10, letterSpacing: 2, fontWeight: '700', marginBottom: 16 },
  title: { fontSize: 43, lineHeight: 48, letterSpacing: -1.8, fontWeight: '800', color: '#253F35' },
  description: { fontSize: 16, lineHeight: 25, color: '#687269', marginTop: 18, maxWidth: 350 },
  note: { flexDirection: 'row', gap: 12, paddingVertical: 20, borderTopWidth: 1, borderBottomWidth: 1, borderColor: '#E3E3D8' },
  dot: { width: 7, height: 7, borderRadius: 4, backgroundColor: '#729064', marginTop: 6 },
  noteCopy: { flex: 1 },
  noteTitle: { color: '#253F35', fontSize: 14, fontWeight: '700', marginBottom: 6 },
  noteText: { color: '#687269', fontSize: 13, lineHeight: 20 },
  devPanel: { marginTop: 24, padding: 18, borderRadius: 18, backgroundColor: '#F0EEE5' },
  devLabel: { fontSize: 9, fontWeight: '700', letterSpacing: 1.6, color: '#687269' },
  devUrl: { marginTop: 8, color: '#3C5748', fontSize: 12 },
  button: { marginTop: 15, flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', gap: 10, paddingHorizontal: 18, paddingVertical: 14, borderRadius: 12, backgroundColor: '#253F35', minHeight: 48 },
  buttonPressed: { opacity: 0.7 },
  buttonText: { color: '#FFFFFF', fontSize: 14, fontWeight: '600' },
  connectionText: { fontSize: 12, lineHeight: 18, color: '#526C48', marginTop: 12 },
  error: { color: '#A73729' },
  footer: { fontSize: 8, lineHeight: 14, textAlign: 'center', letterSpacing: 1.4, color: '#687269', marginTop: 25 },
});
