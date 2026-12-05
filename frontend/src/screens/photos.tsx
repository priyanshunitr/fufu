import { Redirect, router } from "../navigation";
import { Screen, Button, Loading } from "../components/ui";
import { useAuth } from "../features/auth/AuthProvider";
import { PhotoEditor } from "../features/dating/PhotoEditor";

export default function Photos() {
  const { user, loading } = useAuth();
  if (loading) return <Loading />;
  if (!user?.onboarded) return <Redirect href="/" />;
  return (
    <Screen
      title="Edit photos"
      subtitle="Up to six photos. Only your dating profile uses these photos."
    >
      <PhotoEditor />
      <Button
        title="Back to profile"
        secondary
        onPress={() => router.replace("/(tabs)/profile")}
      />
    </Screen>
  );
}
