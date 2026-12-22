import { StatusBar } from 'expo-status-bar';
import { StyleSheet, Text, View } from 'react-native';

import PixodusPhotos from './modules/pixodus-photos';

export default function App() {
  const status = PixodusPhotos.getAuthorizationStatus();

  return (
    <View style={styles.container}>
      <Text style={styles.title}>Pixodus</Text>
      <Text style={styles.tagline}>Let my pixels go.</Text>
      <Text style={styles.status}>Photo access: {status}</Text>
      <StatusBar style="auto" />
    </View>
  );
}

const styles = StyleSheet.create({
  container: { flex: 1, alignItems: 'center', justifyContent: 'center' },
  title: { fontSize: 32, fontWeight: '700' },
  tagline: { marginTop: 8, fontSize: 16, opacity: 0.6 },
  status: { marginTop: 24, fontSize: 14 },
});
