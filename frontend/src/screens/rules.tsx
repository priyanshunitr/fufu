import { router } from "../navigation";
import { Screen, Card, Body, Button } from "../components/ui";
export default function Rules() {
  return (
    <Screen
      title="Room for everyone."
      subtitle="A few shared rules make better conversations."
    >
      <Card>
        <Body>18+ only. Be honest about your age and identity.</Body>
        <Body>
          Respect consent. Joining a community is not romantic interest. After
          liking someone, you can send one introduction. Wait for a reply or a
          like back before sending more.
        </Body>
        <Body>
          Keep discussions respectful. Harassment, hate, sexual exploitation,
          explicit sexual content, threats, scams, and sharing someone’s private
          information are not allowed.
        </Body>
        <Body>
          Post relevant content. Avoid spam, deceptive links, and impersonation.
        </Body>
        <Body>
          Your community name and posts are visible to other members of that
          community. Your email, birthday, and private dating preferences stay
          private.
        </Body>
        <Body>
          Use reporting and blocking if something is wrong. Account and content
          controls are available from Profile.
        </Body>
        <Body>
          This is an independent app. Email verification verifies an inbox, not
          identity, enrollment, or institute endorsement.
        </Body>
      </Card>
      <Button title="Back" secondary onPress={() => router.back()} />
    </Screen>
  );
}
