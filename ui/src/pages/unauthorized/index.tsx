// SPDX-License-Identifier: MIT
import { BrandMark, Button } from "../../components";
import { useBrand } from "../../shell/brand";
import { useSession, useSessionState } from "../../shell/session";

/** AUTH-5: the fixed message (with the deployment's product name), the signed-in email and a sign-out. No navigation, no data. */
export default function Unauthorized() {
  const brand = useBrand();
  const session = useSession();
  const { signOut } = useSessionState();
  return (
    <div className="public-column">
      <div style={{ fontSize: "var(--fs-18)", fontWeight: 600 }}>
        <BrandMark />
        {brand.name}
      </div>
      <h1>You are not authorized to use {brand.name}. Reach out to your admin.</h1>
      <p className="muted">Signed in as {session.email}</p>
      <Button block onClick={() => void signOut()}>
        Sign out
      </Button>
    </div>
  );
}
