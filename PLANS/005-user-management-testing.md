# User Management Test Guide

Use a fresh development database and a private browser window. The PINs below assume the default settings.

1. At **Enter Access PIN**, enter `1234`. The admin dashboard should open. Select **Users** under **Manage**.
2. Select **Add User**, enter a name and a four-digit access PIN such as `0234`, and save. The user should appear in the list without displaying their PIN.
3. Try creating another user with the same PIN. The form should show an error without closing.
4. Edit the existing user's name and leave the PIN blank. In a separate browser profile, sign in with `0234` and confirm `/api/users/me` identifies the renamed user.
5. Change the user's PIN. The old PIN should be rejected on a fresh sign-in and the new one should identify the same user.
6. Delete the user and confirm that their PIN no longer works and their existing user session no longer resolves.
7. In a fresh session, confirm `0000` unlocks the site without admin privileges. Open **Admin** and enter `1234` to manage users. An unrecognized PIN should not unlock the site.

The HTTP integration test covers the same server-side flow against a temporary SQLite database: `go test . -run TestManageUsersAndSignIn` (requires CGO and a C compiler).

If an installed app still shows the old menu after deploying, close and reopen it or reload the browser page so the updated service worker can load the new assets.
