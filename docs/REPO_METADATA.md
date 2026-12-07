# Repository Metadata

Canonical values for the GitHub repo's **About** section (description, topics,
homepage). Writes to repo settings are blocked from the cloud session, so apply
these manually or with an authenticated local `gh`.

## Description

```
DVWA-style training platform for OTP & 2FA vulnerabilities — 14 labs, 4 difficulty levels, flags & scoreboard. Go + SQLite, single binary.
```

## Topics

```
otp 2fa totp authentication security-training ctf appsec vulnerable-by-design web-security pentesting infosec golang sqlite dvwa educational
```

Old PHP-era topics to drop: `google-authenticator`, `php`, `otp-applications`,
`multifactor`, `otp-bypass`, `vulnerable`.

## Homepage

The old demo links are dead (`otp-2fa.mohammeddanishamber.com`,
`otp-2fa.000webhostapp.com`, the `mohammeddanishamber.com/...` project page).
Clear the homepage field, or point it at the docs once hosted.

## Apply

Via the GitHub UI: repo page → **About** (gear icon) → edit description, topics
and website.

Or with an authenticated local `gh`:

```bash
gh repo edit mddanish/Vulnerable-OTP-Application \
  --description 'DVWA-style training platform for OTP & 2FA vulnerabilities — 14 labs, 4 difficulty levels, flags & scoreboard. Go + SQLite, single binary.'
```

```bash
gh api -X PUT repos/mddanish/Vulnerable-OTP-Application/topics \
  -f 'names[]=otp' -f 'names[]=2fa' -f 'names[]=totp' -f 'names[]=authentication' \
  -f 'names[]=security-training' -f 'names[]=ctf' -f 'names[]=appsec' \
  -f 'names[]=vulnerable-by-design' -f 'names[]=web-security' -f 'names[]=pentesting' \
  -f 'names[]=infosec' -f 'names[]=golang' -f 'names[]=sqlite' -f 'names[]=dvwa' -f 'names[]=educational'
```
