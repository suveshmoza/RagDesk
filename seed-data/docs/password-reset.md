# Password reset

Password reset is for accounts that sign in with an email and a password. Accounts that sign in through an identity provider follow a different path, described under Common failures.

## How to reset

1. Open the login page and choose **Forgot password**.
2. Enter the work email associated with your Northstar Desk account.
3. Open the reset link within 30 minutes.
4. Choose a new password with at least 12 characters.

The reset email is sent only when that email belongs to a password account in the org slug on the login form.
The page shows the same confirmation whether or not the email exists, so the form cannot be used to discover accounts.
Each new request invalidates the previous unused link for that user.

## Password rules

The new password must be at least 12 characters and must include at least one letter and one number.
It must not equal the email address or the part of the email before `@`.
The previous five passwords for that user cannot be reused.
Passwords are not read back by support. A reset is the only way to replace a forgotten password.

## Common failures

If no email arrives within five minutes, check spam and confirm the org slug is correct.
SSO-managed accounts cannot use password reset; contact your IdP admin instead.
After five failed reset attempts in one hour, resets are locked until a Northstar admin unlocks the user.

A failed attempt is an expired link, a reused link, or a password that breaks the rules above. Opening the email without submitting the form is not an attempt.
The lock lasts until an admin unlocks the user. It does not clear itself after an hour.
An SSO user who submits the forgot-password form still sees the generic confirmation, and no email is sent.

## After a successful reset

All other sessions for that user end immediately, including sessions on other devices.
The reset link cannot be used a second time.
The user signs in with the new password on the org login page. A bookmark of the reset URL does not sign them in.

## Admin unlock

An admin unlocks a locked user under **Settings → Members**, on that member's row, with **Unlock resets**.
Unlock clears the attempt counter. It does not change the password and does not email a new link.
The unlocked user must request a new reset or sign in with the current password.
A member cannot unlock themselves or another member.
