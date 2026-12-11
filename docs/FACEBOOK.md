# Connecting Facebook Pages

Facebook Login is owned by Meta, not by TryPost. Every domain that starts a
Facebook login needs its own Meta app: the app ID is public, the app secret is
private to the server, and Meta refuses redirect URIs that belong to another
app.

That is why the hosted TryPost works out of the box: its servers hold TryPost's
own Meta app credentials. The upstream source does not include them —
`.env.example` ships `FACEBOOK_CLIENT_ID=` and `FACEBOOK_CLIENT_SECRET=` blank on
purpose, exactly like this port.

On your own server you need to create one Meta app (about five minutes) and put
its two values in `.env`. You do **not** need App Review or a business
verification when the app is only used by you to manage Pages you already
administer; the app can stay in Development mode.

> The original self-hosted image behaves the same way. It redirects to
> Facebook even when the two values are blank, and Facebook answers
> **"Invalid App ID"**. That redirect is not a connection; it only becomes one
> once a real app ID and secret are present.

## 1. Create the app

1. Open <https://developers.facebook.com/apps/> and sign in with the Facebook
   account that manages your Pages.
2. **Create app**. Pick **Other** as the use case, then **Business** as the app
   type. Name it anything, for example `TryPost self-hosted`.
3. In the app dashboard open **Add product** and add **Facebook Login**
   (choose **Web** if asked).

## 2. Point it at this instance

In **Facebook Login → Settings**:

- **Valid OAuth Redirect URIs:**
  `https://kiwi.mirainikki.xyz/accounts/facebook/callback`
- **Client OAuth Login:** on
- **Web OAuth Login:** on

In **App settings → Basic**:

- **App Domains:** `kiwi.mirainikki.xyz`
- **Privacy Policy URL:** anything on your domain, for example
  `https://kiwi.mirainikki.xyz/privacy`

## 3. Put the credentials on the server

In **App settings → Basic** copy **App ID** and **App Secret**, then edit
`/home/ubuntu/whimsy/.env`:

```dotenv
FACEBOOK_CLIENT_ID=123456789012345
FACEBOOK_CLIENT_SECRET=abcdef0123456789abcdef0123456789
FACEBOOK_CLIENT_REDIRECT=https://kiwi.mirainikki.xyz/accounts/facebook/callback
```

Restart the container:

```bash
cd /home/ubuntu/whimsy && docker compose up -d
```

## 4. Connect

Open **Settings → Channels → Connect → Facebook Page**. Facebook asks for
access to your Pages, then the instance stores a Page token per Page. From then
on, scheduling and publishing text, photos, videos and albums works normally.

## If you already have an app

If you have access to the server that runs the hosted original, you can reuse
its app: copy `FACEBOOK_CLIENT_ID` and `FACEBOOK_CLIENT_SECRET` into this
`.env`, and add this instance's callback URL to that app's **Valid OAuth
Redirect URIs**. Nothing else needs to change.

## The same rule for other networks

X, LinkedIn, Instagram, Threads, TikTok, YouTube, Pinterest, Google Business and
Discord all use the same app-per-domain model. Telegram is different: it only
needs a bot token from [@BotFather](https://t.me/BotFather), no Meta-style app.
Once credentials for any of them are present, the Go implementation can connect
and publish through the same code path as Facebook.
