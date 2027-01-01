# Settings: everything in it

Signing up and signing in, keeping an account safe, what Taskiem tells you and where, linking WhatsApp, Telegram and Slack, the business's profile, the parts of Taskiem a business turns on, its plan and bills, languages, keys, single sign-on, its own WhatsApp number, and inviting a Taskiem field agent.

## Signing up

Starting on Taskiem: making an account, and a first business, on the web, on the phone and in chat.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Welcome to Taskiem: start with your phone number | Screen | The first page, Welcome to Taskiem | The first screen, Welcome to Taskiem | No | `settings/signing-up.md` | Written | `route:/` `web:pages/WayIn#WayIn` `phone:screens/welcome#WelcomeScreen` `phone:main#_Home` |
| Get a code on your phone number | Action | Welcome to Taskiem, Your phone number, Continue | Welcome to Taskiem, Your phone number, Continue | No | `settings/signing-up.md` | Written | `api:POST /v1/auth/phone/start` `web:pages/WayIn#WayIn` `phone:screens/welcome#WelcomeScreen` |
| Type the code you were sent | Action | Enter the code | Enter the code | No | `settings/signing-up.md` | Written | `web:pages/WayIn#CodeField` `api:POST /v1/auth/phone/verify` `phone:screens/welcome#WelcomeScreen` |
| Send a new code | Action | Enter the code | Enter the code | No | `settings/signing-up.md` | Written | `web:pages/WayIn#WayIn` `phone:screens/welcome#WelcomeScreen` `api:POST /v1/auth/phone/start` |
| Send by SMS instead | Action | Enter the code | Enter the code | No | `settings/signing-up.md` | Written | `web:pages/WayIn#WayIn` `phone:screens/welcome#WelcomeScreen` `api:POST /v1/auth/phone/start` |
| Use another number | Action | Enter the code | Enter the code | No | `settings/signing-up.md` | Written | `web:pages/WayIn#WayIn` `phone:screens/welcome#WelcomeScreen` |
| Make your account: your name | Action | Make your account | Make your account | No | `settings/signing-up.md` | Written | `api:POST /v1/auth/phone/create` `web:pages/WayIn#WayIn` `phone:screens/welcome#WelcomeScreen` |
| I'm 18 or over | Setting | Make your account | Make your account | No | `settings/signing-up.md` | Written | `api:POST /v1/auth/phone/create` `web:pages/WayIn#WayIn` `phone:screens/welcome#WelcomeScreen` |
| I agree to Taskiem's terms and privacy notice | Setting | Make your account; Start your business | Make your account; Start with Taskiem | Reply "yes" when signing up in chat | `settings/signing-up.md` | Written | `api:POST /v1/auth/phone/create` `api:POST /v1/signup` `web:pages/WayIn#WayIn` `web:pages/EmailSignup#EmailSignup` `phone:screens/welcome#WelcomeScreen` `phone:screens/sign_up#SignUpScreen` |
| The sign-in code, sent by WhatsApp or SMS | Message | Enter the code | Enter the code | Comes on WhatsApp or by SMS | `settings/signing-up.md` | Written | `api:POST /v1/auth/phone/start` `api/phone_signin.go` |
| A code works for 10 minutes | Limit | Enter the code | Enter the code | No | `settings/signing-up.md` | Written | `api:POST /v1/auth/phone/verify` `api/phone_signin.go` |
| At most 5 codes to a number in an hour | Limit | Welcome to Taskiem | Welcome to Taskiem | No | `settings/signing-up.md` | Written | `api:POST /v1/auth/phone/start` `api/phone_signin.go` |
| Five wrong codes lock the number for an hour | Limit | Enter the code | Enter the code | No | `settings/signing-up.md` | Written | `api:POST /v1/auth/phone/verify` `api/phone_signin.go` |
| A new code can be asked for after 60 seconds | Limit | Enter the code | Enter the code | No | `settings/signing-up.md` | Written | `web:pages/WayIn#WayIn` `phone:screens/welcome#WelcomeScreen` |
| Start your business with email | Action | Start your business (Sign up your business with email) | Start with Taskiem | No | `settings/signing-up.md` | Written | `web:pages/EmailSignup#EmailSignup` `phone:screens/sign_up#SignUpScreen` `api:POST /v1/signup` |
| Business name | Setting | Start your business | Start with Taskiem, Business or organisation name | Asked when signing up in chat | `settings/signing-up.md` | Written | `web:pages/EmailSignup#EmailSignup` `phone:screens/sign_up#SignUpScreen` `api:POST /v1/signup` `api/chat_signup.go` |
| What does your business do? | Setting | Start your business | Start with Taskiem | Asked when signing up in chat | `settings/signing-up.md` | Written | `web:pages/EmailSignup#EmailSignup` `phone:screens/sign_up#SignUpScreen` `api:POST /v1/signup` |
| A business name is 2 to 80 letters | Limit | Start your business | Start with Taskiem | Signing up in chat | `settings/signing-up.md` | Written | `web:pages/EmailSignup#EmailSignup` `api:POST /v1/signup` `api/chat_signup.go` |
| A password has at least 12 characters | Limit | Start your business; Choose a new password; Account, Password | Start with Taskiem; Choose a new password; Set a password | No | `settings/signing-up.md` | Written | `web:pages/EmailSignup#EmailSignup` `web:pages/Password#ChangePassword` `web:pages/Password#ResetPassword` `phone:screens/sign_up#SignUpScreen` `phone:screens/forgot_password#ResetPasswordScreen` `api:POST /v1/signup` |
| Confirm your email address | Action | The link in the email; Get started, Send the link again | The link opens in the browser | No | `settings/signing-up.md` | Written | `route:/verify-email` `api:POST /v1/me/email/verify` `api:POST /v1/me/email/verify/resend` |
| Send the confirmation email again | Action | Get started, Send the link again | No | No | `settings/signing-up.md` | Written | `api:POST /v1/me/email/verify/resend` `route:/start` |
| "Confirm your email for Taskiem", by email | Message | Your email | Your email | No | `settings/signing-up.md` | Written | `api/onboarding.go` `api:POST /v1/me/email/verify/resend` |
| Sign up in WhatsApp or Telegram | Action | No | No | Type "sign up", "start" or "new business" | `settings/signing-up.md` | Written | `api/chat_signup.go` |
| Start in Slack | Action | Welcome to Taskiem, Start in Slack | No | Add Taskiem to Slack, then answer its questions | `settings/signing-up.md` | Written | `web:pages/WayIn#WayIn` `api/slack.go` |
| Say you already use Taskiem, to link this chat by email | Action | Link your chat (the link in the email), Link this chat or This is not mine | No | Tap "I use Taskiem", then send your email | `settings/signing-up.md` | Written | `api/chat_doors.go` `route:/link-chat` |
| Say you are a customer, not a business | Action | No | No | Tap "I'm a customer" | `settings/signing-up.md` | Written | `api/chat_signup.go` |
| What do you sell, and how do customers pay you? | Setting | No | No | Asked when signing up in chat | `settings/signing-up.md` | Written | `api/chat_signup.go` |
| At most 3 businesses made from one number in a day, by chat | Limit | No | No | Signing up in chat | `settings/signing-up.md` | Written | `api/chat_signup.go` |
| Open a business's chat link before you have an account | Screen | The business's chat link, Chat here in your browser (Chat on Taskiem where it takes WhatsApp too); then "Chat with" the business | The business's chat link, "Chat with" the business | No | `settings/signing-up.md` | Written | `phone:screens/chat_link#ChatLinkScreen` `web:pages/WayIn#WayIn` |
| Go on to a business's chat on WhatsApp instead | Action | The business's chat link, Chat on WhatsApp | The business's chat link, Chat on WhatsApp instead | No | `settings/signing-up.md` | Written | `phone:screens/chat_link#ChatLinkScreen` |
| "This link no longer works" for an old chat link | Screen | The business's chat link | The business's chat link | No | `settings/signing-up.md` | Written | `phone:screens/chat_link#ChatLinkScreen` |
| Agree to new terms | Action | The bar at the top of every page, I agree or Not now | No | No | `settings/signing-up.md` | Written | `api:POST /v1/me/terms` |
| Update Taskiem, when the app is too old | Screen | No | Update Taskiem | No | `settings/signing-up.md` | Written | `phone:main#_Home` |
| A new account can wait 15 minutes on Make your account | Limit | Make your account | Make your account | No | `settings/signing-up.md` | Written | `api:POST /v1/auth/phone/create` `api/phone_signin.go` |
| Five accounts with an email from one internet connection in a day | Limit | Start your business | Start with Taskiem | No | `settings/signing-up.md` | Written | `api:POST /v1/signup` `api/onboarding.go` |
| An answer waits 30 minutes when signing up in chat; cancel stops it | Limit | No | No | Signing up in chat | `settings/signing-up.md` | Written | `api/chat_signup.go` |
| Share my number, the last step on Telegram | Action | No | No | Telegram: tap Share my number | `settings/signing-up.md` | Written | `api/chat_signup.go` |
| Signing up in chat is open to Nigerian numbers first | Limit | No | No | Signing up in chat | `settings/signing-up.md` | Written | `api/chat_signup.go` |
| At most 5 businesses or workflows started by one person in a day | Limit | Start something | Start something | No | `settings/signing-up.md` | Written | `api:POST /v1/me/start` `api/start.go` |
| "This is not a chat link", for a link copied wrongly | Screen | The business's chat link | "This link doesn't open a chat with any business" | No | `settings/signing-up.md` | Written | `web/src/pages/ChatLinkPage.tsx` `phone:screens/chat_link#ChatLinkScreen` |
| Sign up by talking to Taskiem inside the app | Action | No | No | No | None | Not for users: the screen is in the code but nothing opens it | `phone:screens/app_sign_up#AppSignUpScreen` `api:POST /v1/signup/app/code` `api:POST /v1/signup/app/verify` `api:POST /v1/signup/app/turn` |

## Signing in and out

Every way into Taskiem, on the web, the phone and from a chat, and signing out.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Sign in with your phone number | Action | Welcome to Taskiem | Welcome to Taskiem | No | `settings/signing-in.md` | Written | `web:pages/WayIn#WayIn` `phone:screens/welcome#WelcomeScreen` `api:POST /v1/auth/phone/start` `api:POST /v1/auth/phone/verify` |
| Sign in with email and password | Action | Sign in to Taskiem | Sign in to Taskiem | No | `settings/signing-in.md` | Written | `web:pages/Login#EmailLogin` `phone:screens/sign_in#SignInScreen` `phone:screens/sign_in#AuthButton` `api:POST /v1/auth/login` |
| Sign in with a passkey | Action | Sign in with email, Sign in with a passkey | Sign in with email, the round Passkey button | No | `settings/signing-in.md` | Written | `web:pages/Login#EmailLogin` `phone:screens/sign_in#SignInScreen` `api:POST /v1/auth/passkey` `api:POST /v1/auth/passkey/options` |
| Sign in with a code sent to WhatsApp or Telegram | Action | Sign in with email, Sign in with WhatsApp or Telegram | Sign in with email, the round WhatsApp or Telegram button | No | `settings/signing-in.md` | Written | `web:pages/Login#ChatSignIn` `phone:screens/sign_in#SignInScreen` `api:POST /v1/auth/chat/start` `api:POST /v1/auth/chat/verify` |
| Sign in with your company's account (single sign-on) | Action | Sign in to Taskiem, Continue with single sign-on | No | No | `settings/signing-in.md` | Written | `web:pages/Login#EmailLogin` `api:POST /v1/auth/sso/discover` `api:POST /v1/auth/sso/saml/acs` |
| Owner? Use your password | Action | Sign in to Taskiem, when the company signs in its own way | No | No | `settings/signing-in.md` | Written | `web:pages/Login#EmailLogin` |
| Get a link that signs you in on the web | Action | The link opens a page with a Sign in button | No | Type "sign in", "log in" or "web link", or Your account, Sign in on the web | `settings/signing-in.md` | Written | `chat:account.signin` `api:POST /v1/auth/chat/link` `api:POST /v1/auth/chat/link/peek` |
| The sign-in code sent to your chat | Message | No | No | WhatsApp or Telegram | `settings/signing-in.md` | Written | `api:POST /v1/auth/chat/start` `api/chat_signin.go` |
| "You signed in to Taskiem on the web with your chat", to your chat and email | Message | Your email | Your email | WhatsApp or Telegram | `settings/signing-in.md` | Written | `api/chat_signin.go` |
| A code sent to your chat works for 10 minutes | Limit | Sign in with WhatsApp or Telegram | Sign in with a code | WhatsApp or Telegram | `settings/signing-in.md` | Written | `api:POST /v1/auth/chat/verify` `api/chat_signin.go` |
| At most 5 codes to your chat in an hour | Limit | Sign in with WhatsApp or Telegram | Sign in with a code | No | `settings/signing-in.md` | Written | `api:POST /v1/auth/chat/start` `api/chat_signin.go` |
| A sign-in link from chat works once, for 10 minutes | Limit | The link's page | No | Type "sign in" | `settings/signing-in.md` | Written | `api:POST /v1/auth/chat/link` `api/chat_signin.go` |
| A chat linked less than 24 hours ago cannot send a sign-in or password link | Limit | No | No | Type "sign in" or "password" | `settings/signing-in.md` | Written | `api/chat_doors.go` `api/chat_signin.go` |
| Sign out | Action | The foot of the menu, Sign out; on You, Settings, Sign out; in a chat with a business, its menu | Settings, Sign out of this phone | No | `settings/signing-in.md` | Written | `api:POST /v1/auth/logout` `phone:screens/signed_in#SignedInScreen` |
| Sign out everywhere | Action | Chat, Taskiem, type "sign out everywhere" | Chats, Taskiem, type "sign out everywhere" | Type "sign out everywhere" | `settings/app-lock-and-phones.md` | Written | `api/chat_signin.go` |
| Install Taskiem on your computer or phone from the browser | Action | The foot of the menu, Install the app | No | No | `settings/signing-in.md` | Written | `route:/` |
| A browser is signed out 12 hours after signing in | Limit | Any page | No | No | `settings/signing-in.md` | Written | `api/auth.go` |
| The app stays signed in until 30 days without use, 180 days at the most | Limit | No | The app | No | `settings/signing-in.md` | Written | `api/devices.go` |
| At most 3 sign-in links from chat in an hour | Limit | No | No | Type "sign in" | `settings/signing-in.md` | Written | `api/chat_signin.go` |
| "Not signed out yet", when the internet is off | Screen | Sign out | No | No | `settings/signing-in.md` | Written | `web/src/auth.tsx` |
| Signing out with voice recordings not sent: Sign out anyway? | Action | Sign out | Sign out of this phone | No | `settings/signing-in.md` | Written | `phone:screens/signed_in#SignedInScreen` |
| "New sign-in to Taskiem", by email | Message | Your email | Your email | No | `settings/signing-in.md` | Written | `api/chat_signin.go` |

## Forgotten password

Getting back in with a new password.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Reset your password | Screen | Sign in with email, Forgot password? | Sign in with email, Forgot password? | No | `settings/forgotten-password.md` | Written | `web:pages/Password#ForgotPassword` `phone:screens/forgot_password#ForgotPasswordScreen` `api:POST /v1/auth/password/forgot` |
| Get a link to choose a new password, in your chat | Action | Choose a new password (the link's page) | No | Type "password" | `settings/forgotten-password.md` | Written | `api/chat_signin.go` `web:pages/Password#ResetPassword` |
| Choose a new password | Action | Choose a new password (the link's page) | Choose a new password | No | `settings/forgotten-password.md` | Written | `web:pages/Password#ResetPassword` `phone:screens/forgot_password#ResetPasswordScreen` `api:POST /v1/auth/password/reset` |
| Send the reset email again | Action | Reset your password, asked for again | Check your email, Send it again | No | `settings/forgotten-password.md` | Written | `web:pages/Password#ForgotPassword` `phone:screens/forgot_password#ForgotPasswordScreen` |
| "Reset your Taskiem password", by email | Message | Your email | Your email | No | `settings/forgotten-password.md` | Written | `api:POST /v1/auth/password/forgot` `api/password.go` |
| "Your Taskiem password was changed", by email | Message | Your email | Your email | No | `settings/forgotten-password.md` | Written | `api/password.go` |
| A reset link by email works once, for 30 minutes | Limit | Choose a new password | Choose a new password | No | `settings/forgotten-password.md` | Written | `api:POST /v1/auth/password/reset` `api/password.go` |
| A password link from chat works once, for an hour | Limit | Choose a new password | No | Type "password" | `settings/forgotten-password.md` | Written | `api/chat_signin.go` |
| Change your password signs out every other phone and computer | Limit | Account, Password; Choose a new password | Choose a new password | Type "password" | `settings/forgotten-password.md` | Written | `web:pages/Password#ChangePassword` `api/password.go` |
| A first password must be set within 10 minutes of signing in | Limit | Account, Set a password | Add a way to sign in on a new phone | No | `settings/forgotten-password.md` | Written | `api/password.go` `api/passkeys.go` |
| "Open this link to choose your password", in your chat | Message | No | No | WhatsApp or Telegram | `settings/forgotten-password.md` | Written | `api/chat_signin.go` |
| At most 3 password links from chat, then one every 10 minutes | Limit | No | No | Type "password" | `settings/forgotten-password.md` | Written | `api/chat_signin.go` |

## Proving it's you on a new device

The second check before a business opens on a phone or computer it has not seen, and adding a way to pass it.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Prove it's you | Screen | Prove it's you | Prove it's you | No | `settings/proving-its-you.md` | Written | `route:/second-proof` `web:pages/Switch#ProofStep` `phone:screens/second_proof#SecondProof` |
| Prove it with your passkey | Action | Prove it's you, Use your passkey | Prove it's you | No | `settings/proving-its-you.md` | Written | `api:POST /v1/auth/second-proof/passkey` `api:POST /v1/auth/second-proof/passkey/options` `web:pages/Switch#ProofStep` `phone:screens/second_proof#SecondProof` |
| Prove it with a link by email | Action | Prove it's you, Email me a link, then I've opened the link | Prove it's you | No | `settings/proving-its-you.md` | Written | `api:POST /v1/auth/second-proof/email/start` `api:POST /v1/auth/second-proof/email/verify` `web:pages/Switch#ProofStep` `phone:screens/second_proof#SecondProof` |
| Prove it with your password | Action | Prove it's you, Confirm with my password | Prove it's you | No | `settings/proving-its-you.md` | Written | `api:POST /v1/auth/second-proof/password` `web:pages/Switch#ProofStep` `phone:screens/second_proof#SecondProof` |
| "Confirm it is you signing in to Taskiem", by email | Message | Your email | Your email | No | `settings/proving-its-you.md` | Written | `api:POST /v1/auth/second-proof/email/start` `api/second_proof.go` |
| The link to prove it's you works for 15 minutes | Limit | Prove it's you | Prove it's you | No | `settings/proving-its-you.md` | Written | `api/second_proof.go` `api:POST /v1/auth/second-proof/email/verify` |
| Add a way to sign in on a new phone | Screen | Account, "Add a way to sign in on a new phone"; a step before a new business opens | Settings, "Add a way" on the reminder; the page "Sign in on a new phone" | No | `settings/proving-its-you.md` | Written | `phone:screens/sign_in_way#SignInWayScreen` `phone:screens/signed_in#SignedInScreen` `web:pages/Account#Account` |
| Confirm it's you before changing how you sign in | Action | Account, before a change: your password or authenticator code | Settings, before a change | No | `settings/proving-its-you.md` | Written | `web:pages/Account#ProofField` `phone:screens/settings_more#ProofField` `api:POST /v1/me/step-up/options` |
| Three links an hour to prove it's you | Limit | Prove it's you | Prove it's you | No | `settings/proving-its-you.md` | Written | `api/second_proof.go` `api:POST /v1/auth/second-proof/email/start` |
| The link opened in another browser says to open it where it was asked for | Message | The link's page | The link's page | No | `settings/proving-its-you.md` | Written | `web/src/pages/You.tsx` |
| A device not used for 90 days must be proved again | Limit | Prove it's you | Prove it's you | No | `settings/proving-its-you.md` | Written | `api/personal.go` |
| Moving your own money, or changing how you sign in, waits for the proof | Limit | You, Wallet; Account | You, Wallet; Settings | No | `settings/proving-its-you.md` | Written | `api/personal.go` `api/you_wallet.go` |
| No way to prove it's you on this device | Message | Prove it's you | Prove it's you | No | `settings/proving-its-you.md` | Written | `web:pages/Switch#ProofStep` `phone:screens/second_proof#SecondProof` |
| An email alone does not let you in without your number | Limit | Sign in | Sign in | No | `settings/proving-its-you.md` | Written | `api/password.go` |

## Switching between your businesses and You

Moving between the businesses you work in and your own side.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Switch to | Screen | The name at the top of the menu, Switch to | Chats, the three dots, Switch to You or a business; Settings, Your businesses | Type "switch", or Your account, Switch business | `settings/switching.md` | Written | `web:pages/Switch#Switcher` `phone:screens/switcher#SwitcherSheet` `phone:screens/signed_in#SignedInScreen` `chat:account.switch` |
| Work in another business | Action | Switch to, the business | Switch to, the business | Type "switch" and its name | `settings/switching.md` | Written | `web:pages/Switch#Switcher` `phone:screens/switcher#SwitcherSheet` `api:POST /v1/me/switch` `chat:account.switch` |
| Go to You | Action | Switch to, You | Chats, the three dots, Switch to You or a business, You | No | `settings/switching.md` | Written | `web:pages/Switch#Switcher` `phone:screens/switcher#SwitcherSheet` `api:POST /v1/me/switch` |
| Start another business or workflows | Action | The name at the top, Start something | Chats, the three dots, Switch to You or a business, Start a business or workflows | Type "new business" in a linked chat | `you/starting-a-business.md` | Written | `web:pages/Switch#Switcher` `phone:screens/switcher#SwitcherSheet` `api/chat_signup.go` |
| Sign in your company's way before its business opens | Action | Continue with your company's sign-in | No: the app says to open it on the web | No | `settings/switching.md` | Written | `web:pages/Switch#SSOStep` `phone:screens/switcher#SwitcherSheet` |
| Use your passkey before a business opens | Action | Use your passkey | Switch to, the business | No | `settings/switching.md` | Written | `web:pages/Switch#PasskeyStep` `phone:screens/switcher#SwitcherSheet` `api:POST /v1/me/step-up/options` |
| Add a passkey before you can work in a business that needs one | Action | The page Add a passkey, which opens in place of the business | No | No | `settings/switching.md` | Written | `web:pages/Switch#PasskeyStep` `web:pages/Account#Passkeys` `api:POST /v1/me/passkeys` |
| The tabs along the bottom of the app | Screen | The bar along the bottom, on a phone-sized screen | Chats, Today, Wallet, and Orders, School, Results or Deliveries by what you do | No | `chat/home-and-today.md` | Written | `phone:screens/home_tabs#_Tab` `phone:main#_Home` |
| Search everything | Screen | The top of the page on a computer; the magnifying glass in Chat and on a small screen's Home | Chats or Today, the magnifying glass at the top | No | `chat/search.md` | Written | `route:/search` |

## Get started

The checklist a new business sees, and the guide that sets up a first workflow.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Get started, with your setup's checklist | Screen | Get started | Today, Finish setting up: opens the next step in the browser | No | `settings/get-started.md` | Written | `route:/start` |
| Hide this (the checklist) | Action | Get started, Hide this | No | No | `settings/get-started.md` | Written | `api:POST /v1/onboarding/dismiss` `route:/start` |
| Go to getting paid and seeing your money | Action | Get started, Get paid and see your money: Make an invoice, Open Money | No | No | `settings/get-started.md` | Written | `route:/start` |
| Turn Schools on from Get started | Action | Get started, Run a school? Turn Schools on | No | No | `settings/get-started.md` | Written | `route:/start` `api:PUT /v1/settings/areas` |
| Pick your first workflow | Action | Get started, Your first workflow | No | No | `settings/get-started.md` | Written | `route:/start` |
| Show all the templates | Action | Get started, Show all (the number of) templates | No | No | `settings/get-started.md` | Written | `route:/start` |
| Set up a workflow step by step | Screen | Get started, the guide | No | No | `settings/get-started.md` | Written | `route:/start/guide` |
| Fill in the workflow's details | Action | The guide, Fill in the details | No | No | `settings/get-started.md` | Written | `route:/start/guide` |
| Connect what the workflow needs | Action | The guide, Connect | No | No | `settings/get-started.md` | Written | `route:/start/guide` |
| Fill in the settings the workflow reads | Action | The guide, Save | No | No | `settings/get-started.md` | Written | `web:pages/Start#VariableForm` `route:/start/guide` |
| Create and publish the workflow | Action | The guide, Create and publish | No | No | `settings/get-started.md` | Written | `route:/start/guide` |
| Run it once to try it | Action | The guide, Run it once, Run it now | No | No | `settings/get-started.md` | Written | `web:pages/Start#TestRun` `route:/start/guide` |
| Advanced: enter JSON | Setting | The guide, Run it once | No | No | `settings/get-started.md` | Written | `web:pages/Start#TestRun` |
| Open a Taskiem wallet from the guide | Action | The guide, Connect, Open a Taskiem wallet | No | No | `settings/get-started.md` | Written | `route:/start/guide` |
| Receive money from today, offered on Get started | Action | Get started, Receive money from today, Turn it on | No | No | `settings/get-started.md` | Written | `route:/start` |
| Keep my stock, offered on Get started | Action | Get started, Keep my stock | No | No | `settings/get-started.md` | Written | `route:/start` |
| Get started is in the menu only for an owner who had an email when the business was made | Limit | The menu | Today, Finish setting up | No | `settings/get-started.md` | Written | `api/start.go` `api/onboarding.go` |
| "Your first successful run came" and how long after you signed up | Message | Get started | No | No | `settings/get-started.md` | Written | `route:/start` |

## Your account

Your name's page: your phone number, your email, your password and how the app looks.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your account page | Screen | Account (your name at the foot of the menu) | Settings (Chats, then the menu) | No ("account" shows other things) | `settings/your-account.md` | Written | `route:/account` `web:pages/Account#Account` `phone:screens/settings_more#SettingsPage` `phone:screens/signed_in#SignedInScreen` |
| Change number | Action | Account, Phone, Change number; You, Settings, Change number | Settings, Signing in, Change number | No | `settings/your-account.md` | Written | `web:pages/ChangeNumber#ChangeNumber` `phone:screens/signed_in#SignedInScreen` `api:POST /v1/me/phone/start` `api:POST /v1/me/phone/verify` |
| Add a phone | Action | Account, Phone, Add a phone | Settings, Signing in, Add a phone | No | `settings/your-account.md` | Written | `web:pages/ChangeNumber#ChangeNumber` `phone:screens/signed_in#SignedInScreen` `api:POST /v1/me/phone/start` `api:POST /v1/me/phone/verify` |
| Send a code to your old number too | Action | Change number, "Yes, send it a code" | Change number | No | `settings/your-account.md` | Written | `web:pages/ChangeNumber#ChangeNumber` `api:POST /v1/me/phone/start` |
| Prove it's you another way when the old number is gone | Action | Change number, "No, prove it's me another way" | Change number, Prove it's you | No | `settings/your-account.md` | Written | `web:pages/ChangeNumber#ChangeNumber` `phone:screens/second_proof#SecondProof` |
| A number on another account cannot be added | Limit | Change number | Change number | No | `settings/your-account.md` | Written | `api:POST /v1/me/phone/verify` `api/phone_signin.go` |
| Add your email | Action | Account, Add your email, Send the link | Settings, the card with your name, Add your email; Sign in on a new phone, Add an email | Type "email" and the address | `settings/your-account.md` | Written | `web:pages/Account#AddEmail` `phone:screens/settings_more#_YouCardState` `phone:screens/sign_in_way#SignInWayScreen` `api:POST /v1/me/email` |
| Confirm the email you added | Action | The link in the email | The link opens on the web | No | `settings/your-account.md` | Written | `api:POST /v1/auth/email/confirm` `api/chat_doors.go` |
| "Confirm your email for Taskiem", for an email you added | Message | Your email | Your email | No | `settings/your-account.md` | Written | `api:POST /v1/me/email` `api/chat_doors.go` |
| The link to confirm an added email works once, for 24 hours | Limit | The link's page | The link's page | Type "email" and the address | `settings/your-account.md` | Written | `api/chat_doors.go` `api:POST /v1/auth/email/confirm` |
| At most 3 emails to confirm an address, then one every 20 minutes | Limit | Account, Add your email | Settings, Add your email | Type "email" and the address | `settings/your-account.md` | Written | `api/chat_doors.go` `api:POST /v1/me/email` |
| See which email your account has | Action | You, Settings, Email (not on Account) | Settings, the card with your name | Type "email" | `settings/your-account.md` | Written | `api/chat_doors.go` `web:pages/Account#Account` `phone:screens/settings_more#_YouCardState` |
| Change password | Action | Account, Password, Change password | No | Type "change password" on WhatsApp or Telegram for a link (the link in the Taskiem chat does not work) | `settings/your-account.md` | Written | `web:pages/Password#ChangePassword` `api:POST /v1/me/password` `api/chat_signin.go` |
| Set password, when you have none | Action | Account, Password, Set password | Sign in on a new phone, Set a password | Type "password" on WhatsApp or Telegram for a link, once your email is confirmed | `settings/your-account.md` | Written | `web:pages/Password#ChangePassword` `phone:screens/sign_in_way#SignInWayScreen` `api:POST /v1/me/password` |
| Changing your password signs out your other sessions | Limit | Account, Password | No | No | `settings/your-account.md` | Written | `web:pages/Password#ChangePassword` `api:POST /v1/me/password` |
| Appearance: Light, Dark or Match this device | Setting | Account, Appearance | Settings, This phone, Appearance (Light, Dark or Automatic) | No | `settings/your-account.md` | Written | `web:pages/Account#Account` `phone:screens/signed_in#_AppearanceSheet` |
| Your name, email and role | Screen | Name and role at the foot of the menu; name and email in You, Settings | Settings, the card with your name | No | `settings/your-account.md` | Written | `web:pages/Account#Account` `phone:screens/settings_more#_YouCardState` |
| Get the code by SMS | Action | Change number, "Send by SMS instead" | Change number, "Send by SMS instead" | No | `settings/your-account.md` | Written | `web:pages/ChangeNumber#ChangeNumber` `api:POST /v1/me/phone/start` |
| A code to change your number works for 10 minutes; five codes an hour; five wrong codes lock the number for an hour | Limit | Change number | Change number | No | `settings/your-account.md` | Written | `api/phone_signin.go` |
| Changing your number signs out every other phone and computer | Limit | Change number | Change number | No | `settings/your-account.md` | Written | `api:POST /v1/me/phone/verify` |
| Tell you by chat and email when your sign-in changes: a new number, passkey, PIN, fingerprint, authenticator, or a code on a new device | Message | No | No | Yes | `settings/passkeys-and-codes.md` | Written | `api/account_told.go` |
| A linked WhatsApp moves to the new number, or is unlinked if that number is another account's | Limit | Account, Phone, Change number | Settings, Change number | No | `settings/your-account.md` | Written | `api/phone_signin.go` |
| Get back in after losing your phone or number | Action | Sign in with email, then Change number | Sign in with email, then Change number | "password" for a link, from a chat already linked | `settings/your-account.md` | Written | `api/password.go` `api/chat_signin.go` `api/phone_signin.go` |
| Correct a wrong email you have not confirmed | Action | No | No | Type "email" and the right address | `settings/your-account.md` | Written | `api/chat_doors.go` |
| Change an email that is confirmed | Action | No | No | No | `settings/your-account.md` | Written | `api/chat_doors.go` |
| Change your own name | Action | No | No | No | `settings/your-account.md` | Written | `web/src/pages/You.tsx` |
| Add an email, a password or a passkey with no business | Action | No | No | No | `settings/your-account.md` | Written | `api/personal.go` |
| "Your Taskiem password was changed" | Message | Your email | Your email | No | `settings/your-account.md` | Written | `api/password.go` |
| Add or change your photo | Action | Settings on You, Photo | Settings on You, Add a photo or Change photo | No | `you/your-account.md` | Written | `api:PUT /v1/me/photo` `web:pages/YouAccount#YouPhoto` `phone:screens/you_account#MyPhotoCard` |
| Remove your photo | Action | Settings on You, Photo | Settings on You, Remove | No | `you/your-account.md` | Written | `api:DELETE /v1/me/photo` `web:pages/YouAccount#YouPhoto` `phone:screens/you_account#MyPhotoCard` |

## Passkeys, PIN and authenticator app

The stronger ways to sign in, and what confirms a payment or an approval.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Add a passkey | Action | Account, Passkeys, Add a passkey | Settings, Signing in, Passkeys, Add a passkey | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#Passkeys` `phone:screens/signed_in#PasskeysPage` `api:POST /v1/me/passkeys` `api:POST /v1/me/passkeys/options` |
| Name for this passkey | Setting | Account, Passkeys | No | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#Passkeys` `api:POST /v1/me/passkeys` |
| Your passkeys | Screen | Account, Passkeys | Settings, Signing in, Passkeys | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#Passkeys` `phone:screens/signed_in#PasskeysPage` |
| Remove a passkey | Action | Account, Passkeys, Remove | No | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#Passkeys` `api:DELETE /v1/me/passkeys/{id}` |
| Only sign in with my passkey | Setting | Account, Passkeys, Turn on or Turn off | No | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#Passkeys` `api:PUT /v1/me/passkey-only` |
| "Signing in to Taskiem only with your passkey is now on" (or off), to your chat and email | Message | Your email | Your email | WhatsApp or Telegram | `settings/passkeys-and-codes.md` | Written | `api/passkey_rule.go` `api:PUT /v1/me/passkey-only` |
| Sign in with WhatsApp or Telegram | Setting | Account, Sign in with WhatsApp or Telegram, Turn on or Turn off | No | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#Account` `api:PUT /v1/me/chat-signin` |
| A nudge to add a passkey | Message | A bar at the top of the page | No | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#Passkeys` `phone:screens/signed_in#SignedInScreen` |
| Set your PIN | Action | Account, Your PIN | Settings, Signing in, PIN | Type "pin" on WhatsApp, only for a first PIN when there is no password, passkey or authenticator | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#YourPin` `phone:screens/signed_in#SignedInScreen` `api:PUT /v1/me/pin` `api:PUT /v1/me/whatsapp/pin` `api/whatsapp_pin.go` |
| Change your PIN | Action | Account, Your PIN | Settings, Signing in, PIN | No ("change pin" says where to go) | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#YourPin` `phone:screens/signed_in#SignedInScreen` `api:PUT /v1/me/pin` `api:PUT /v1/me/whatsapp/pin` |
| Remove your PIN | Action | Account, Your PIN, Remove | Settings, Signing in, PIN | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#YourPin` `api:DELETE /v1/me/pin` `api:DELETE /v1/me/whatsapp/pin` |
| Get a code to set your PIN | Action | Account, Your PIN | Settings, Signing in, PIN | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#YourPin` `api:POST /v1/me/pin/code` |
| A PIN is 4 digits, not one digit repeated and not a run like 1234 | Limit | Account, Your PIN | Settings, Signing in, PIN | Type "pin" | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#YourPin` `api:PUT /v1/me/pin` |
| A PIN confirms payments up to ₦100,000 each and ₦200,000 a day | Limit | Account, Your PIN | Settings, Signing in, PIN | Paying in chat | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#YourPin` `api:PUT /v1/me/pin` |
| Five wrong PINs lock it for 15 minutes | Limit | Account, Your PIN | Settings, Signing in, PIN | Paying in chat | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#YourPin` `api:PUT /v1/me/pin` |
| Set up an authenticator app | Action | Account, Authenticator app, Set up an authenticator | No | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#Account` `api:POST /v1/me/totp` |
| Confirm the authenticator app with a code | Action | Account, Authenticator app, Code from the app, Confirm | No | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#Account` `api:POST /v1/me/totp/confirm` |
| Remove the authenticator app | Action | Account, Authenticator app, Remove | No | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#Account` `web:pages/Account#ProofField` `api:DELETE /v1/me/totp` |
| Five wrong authenticator codes in 15 minutes lock it for 15 minutes | Limit | Account, Authenticator app | No | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#Account` `api:POST /v1/me/totp/confirm` |
| Require passkeys for administrators | Setting | Secrets & settings, Security, Turn on or Turn off | No | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Settings#Security` `api:PUT /v1/settings/security` |
| You need a passkey of your own before requiring them | Limit | Secrets & settings, Security | No | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Settings#Security` `api:PUT /v1/settings/security` |
| Turn on paying by fingerprint, and remove a phone from it | Action | Account, Fingerprint on your phones, Remove | Settings, Signing in, Fingerprint | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#Account` `phone:screens/you_fingerprint#FingerprintScreen` `api:DELETE /v1/me/fingerprint/{id}` |
| What each proves: passkey, PIN, fingerprint, authenticator app | Screen | Account | Settings, Signing in | No | `settings/passkeys-and-codes.md` | Written | `web:pages/Account#Account` `api/pin_me.go` `api/fingerprint_me.go` |
| Turning on "Only sign in with my passkey" signs you out unless you used it | Limit | Account | No | No | `settings/passkeys-and-codes.md` | Written | `api/passkey_rule.go` |
| Remove the authenticator when the phone with it is lost | Action | No | No | No | `settings/passkeys-and-codes.md` | Written | `api/governance.go` |
| Get in when the only passkey is lost and only a passkey is allowed | Action | No | No | No | `settings/passkeys-and-codes.md` | Written | `api/passkeys.go` |
| Your email must be confirmed before your password adds a passkey or authenticator | Limit | Account | Settings, Signing in, Passkeys | No | `settings/passkeys-and-codes.md` | Written | `api/passkeys.go` `web:pages/Account#Passkeys` |

## App lock and your phones

Keeping the phone app closed to others, and signing out a phone you no longer have.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| App lock | Setting | No | Settings, This phone, App lock | No | `settings/app-lock-and-phones.md` | Written | `phone:screens/settings_more#_LockSheet` `phone:screens/signed_in#SignedInScreen` |
| Lock the app: Immediately, After 1 minute, After 30 minutes or Off | Setting | No | Settings, This phone, App lock | No | `settings/app-lock-and-phones.md` | Written | `phone:screens/settings_more#_LockSheet` |
| Taskiem is locked: Unlock | Screen | No | When the app opens | No | `settings/app-lock-and-phones.md` | Written | `phone:app/lock#_LockScreen` |
| Your phones | Screen | No | Settings, Signing in, Your phones | No | `settings/app-lock-and-phones.md` | Written | `phone:screens/signed_in#_PhonesPage` |
| Sign out another phone | Action | No | Settings, Signing in, Your phones, Sign out | No | `settings/app-lock-and-phones.md` | Written | `phone:screens/signed_in#_PhonesPage` `api:DELETE /v1/me/devices/{id}` |
| Sign out of this phone or browser | Action | Sign out, at the foot of the menu | Settings, Sign out of this phone | No | `settings/app-lock-and-phones.md` | Written | `phone:screens/signed_in#SignedInScreen` `api:POST /v1/auth/logout` |
| A phone last open on You is not in Your phones | Limit | No | Settings, Signing in, Your phones | No | `settings/app-lock-and-phones.md` | Written | `api/devices.go` |
| A phone stays signed in 30 days without use, 180 days at most; a browser 12 hours | Limit | Sign in | Sign in | No | `settings/app-lock-and-phones.md` | Written | `api/devices.go` `api/auth.go` |
| "1 recording has not been sent. Sign out anyway?" | Message | No | Sign out of this phone | No | `settings/app-lock-and-phones.md` | Written | `mobile/lib/voice/voice_sign_out.dart` |
| See the browsers you are signed in on, or sign one out | Action | No | No | No | `settings/app-lock-and-phones.md` | Written | `api/devices.go` |
| Pay with your fingerprint or face | Setting | No (Account, and Settings on You, list the phones, to remove one) | Settings, Signing in, Fingerprint; on You, Settings, Fingerprint | No | `you/paying-with-pin-and-fingerprint.md` | Written | `phone:screens/signed_in#SignedInScreen` `web:pages/Account#Account` `api:POST /v1/me/fingerprint` `api:DELETE /v1/me/fingerprint/{id}` |

## Notifications

What Taskiem tells you, and whether it comes to your phone, your computer, your chat or your email.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The bell: what needs you | Screen | The bell at the top | No (Today shows what needs you) | No | `settings/notifications.md` | Written | `route:/` `api:POST /v1/notifications/read` |
| Mark notifications as read | Action | The bell | No | No | `settings/notifications.md` | Written | `api:POST /v1/notifications/read` |
| Notifications settings | Screen | Settings, Notifications | Settings, This phone, Notifications (only this phone's; the rest is on the web) | No | `settings/notifications.md` | Written | `route:/settings/notifications` `web:pages/NotificationSettings#NotificationSettings` `phone:screens/signed_in#NotificationsPage` |
| Automatic jobs that fail, on WhatsApp or Telegram, or by email | Setting | Settings, Notifications (only owners are sent it) | No | No | `settings/notifications.md` | Written | `web:pages/NotificationSettings#NotificationSettings` `api:PUT /v1/me/notification-settings` |
| Things to put right, on WhatsApp or Telegram, or by email | Setting | Settings, Notifications | No | No | `settings/notifications.md` | Written | `web:pages/NotificationSettings#NotificationSettings` `api:PUT /v1/me/notification-settings` |
| Jobs you started that finish, on WhatsApp or Telegram, or by email | Setting | Settings, Notifications | No | No | `settings/notifications.md` | Written | `web:pages/NotificationSettings#NotificationSettings` `api:PUT /v1/me/notification-settings` |
| Changes you make, on your chat | Setting | Settings, Notifications | No | No | `settings/notifications.md` | Written | `web:pages/NotificationSettings#NotificationSettings` `api:PUT /v1/me/notification-settings` |
| Daily money summary, on your chat | Setting | Settings, Notifications, Money summaries | No | No | `settings/notifications.md` | Written | `web:pages/NotificationSettings#NotificationSettings` `api:PUT /v1/me/notification-settings` |
| Monthly money email | Setting | Settings, Notifications, Money summaries | No | No | `settings/notifications.md` | Written | `web:pages/NotificationSettings#NotificationSettings` `api:PUT /v1/me/notification-settings` |
| Money summaries are only for people who can see invoices | Limit | Settings, Notifications | No | No | `settings/notifications.md` | Written | `api:PUT /v1/me/notification-settings` `api/notifications.go` |
| Told of the same workflow at most once an hour | Limit | Settings, Notifications | No | No | `settings/notifications.md` | Written | `web:pages/NotificationSettings#NotificationSettings` |
| Order notifications | Setting | Settings, Notifications, "Order notifications" | Settings, "Just for you", "Order notifications" | No | `orders/order-notifications.md` | Written | `web:pages/NotificationSettings#OrderNotifications` `phone:screens/signed_in#SignedInScreen` |
| Show a notification while this tab is in the background | Setting | Settings, Notifications, Chat on this computer | No | No | `settings/notifications.md` | Written | `web:pages/NotificationSettings#ChatOnThisComputer` |
| Play a short sound for a new message | Setting | Settings, Notifications, Chat on this computer | No | No | `settings/notifications.md` | Written | `web:pages/NotificationSettings#ChatOnThisComputer` |
| Notify me on this phone (this device, on the web) | Setting | Settings, Notifications, Notifications when Taskiem is closed | Settings, This phone, Notifications | No | `settings/notifications.md` | Written | `phone:screens/signed_in#NotificationsPage` `web:pages/ChatPush#ChatPush` `api:PUT /v1/me/push` `api:DELETE /v1/me/push` |
| Show what the message says | Setting | Settings, Notifications, Notifications when Taskiem is closed | Settings, This phone, Notifications | No | `settings/notifications.md` | Written | `phone:screens/signed_in#NotificationsPage` `web:pages/ChatPush#ChatPush` `api:PATCH /v1/me/push/{id}` |
| What this phone (or device) tells you: messages from businesses, customers, orders and money, approvals, alerts | Setting | Settings, Notifications, Notifications when Taskiem is closed | Settings, This phone, Notifications, What this phone tells you | No | `settings/notifications.md` | Written | `phone:screens/signed_in#NotificationsPage` `web:pages/ChatPush#ChatPush` `api:PATCH /v1/me/push/{id}` |
| Stop notifications on another device | Action | Settings, Notifications, Your other devices | Settings, This phone, Notifications, Your other devices, Remove | No | `settings/notifications.md` | Written | `phone:screens/signed_in#NotificationsPage` `web:pages/ChatPush#ChatPush` `api:DELETE /v1/me/push/{id}` |
| Open the phone's own settings when notifications are blocked | Action | No | Settings, This phone, Notifications | No | `settings/notifications.md` | Written | `phone:screens/signed_in#NotificationsPage` |
| "Get a notification when a business or customer writes?" | Action | No | Asked after you first sign in: Yes or Not now | No | `settings/notifications.md` | Written | `phone:screens/signed_in#NotificationsPage` `phone:main#_Home` |
| A message from a linked business, on your phone or browser | Message | A browser notification | A phone notification | No | `settings/notifications.md` | Written | `push:business` |
| Choose what another device tells you | Setting | Settings, Notifications, Your other devices, What it tells you | No | No | `settings/notifications.md` | Written | `web:pages/ChatPush#ChatPush` `api:PATCH /v1/me/push/{id}` |
| At most 10 devices for each business; a new one replaces the least used | Limit | Settings, Notifications | Settings, This phone, Notifications | No | `settings/notifications.md` | Written | `engine/push/push.go` |
| A notification waits 12 hours for a device that is off | Limit | Settings, Notifications | Settings, This phone, Notifications | No | `settings/notifications.md` | Written | `engine/push/push.go` |
| Alerts start off for everyone but owners and admins | Limit | Settings, Notifications, What this device tells you | What this phone tells you | No | `settings/notifications.md` | Written | `engine/push/push.go` |
| On an iPhone, add Taskiem to the Home Screen first | Limit | Settings, Notifications | No | No | `settings/notifications.md` | Written | `web:pages/ChatPush#ChatPush` |
| This phone cannot get them (no Google services) | Message | No | Settings, This phone, Notifications | No | `settings/notifications.md` | Written | `phone:screens/signed_in#NotificationsPage` |
| No quiet hours | Limit | No | No | No | `settings/notifications.md` | Written | `api/notifications.go` `engine/push/push.go` |
| A customer wrote | Message | The bell; a browser notification | A phone notification | No | `settings/notifications.md` | Written | `api/customer_chat.go` `push:customers` |
| Something waits for your OK | Message | The bell; a browser notification | A phone notification | Your linked chat | `settings/notifications.md` | Written | `api/whatsapp_approvals.go` `push:approvals` |
| What businesses and people may tell you on You | Setting | Settings on You, Notifications | Settings on You, Notifications | No | `you/your-notifications.md` | Written | `api:PUT /v1/me/notifications` `web:pages/YouAccount#YouNotificationsCard` `phone:screens/you_account#YouNotificationsPage` |

## Linking WhatsApp

Working with Taskiem from your own WhatsApp.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Link your WhatsApp number | Action | Account, WhatsApp, Send a code, then Link | Settings, Chats you work from, WhatsApp | Send the code back to Taskiem in WhatsApp | `settings/link-whatsapp.md` | Written | `web:pages/Account#WhatsApp` `phone:screens/settings_more#WhatsAppPage` `phone:screens/settings_more#_WhatsAppPageState` `api:POST /v1/me/whatsapp` `api:POST /v1/me/whatsapp/verify` |
| Link another number instead | Action | Account, WhatsApp | Settings, Chats you work from, WhatsApp, Link another number | No | `settings/link-whatsapp.md` | Written | `web:pages/Account#WhatsApp` `phone:screens/settings_more#_WhatsAppPageState` `api:POST /v1/me/whatsapp` |
| Link again after a long time without a message | Action | Account, WhatsApp, Link again | Settings, Chats you work from, WhatsApp, Link it again | No (the code must be typed on the page) | `settings/link-whatsapp.md` | Written | `web:pages/Account#WhatsApp` `phone:screens/settings_more#_WhatsAppPageState` `api/chat_dormant.go` |
| Unlink WhatsApp | Action | Account, WhatsApp, Unlink | Settings, Chats you work from, WhatsApp, Unlink | No | `settings/link-whatsapp.md` | Written | `web:pages/Account#WhatsApp` `phone:screens/settings_more#_WhatsAppPageState` `api:DELETE /v1/me/whatsapp` |
| The code to link WhatsApp works for 10 minutes | Limit | Account, WhatsApp | Settings, Chats you work from, WhatsApp | The code | `settings/link-whatsapp.md` | Written | `web:pages/Account#WhatsApp` `api:POST /v1/me/whatsapp/verify` |
| Link a chat from the email it sent you | Screen | Link your chat | No (opens in the phone's browser) | Tap "I use Taskiem", then send your email | `settings/link-whatsapp.md` | Written | `route:/link-chat` `api:POST /v1/me/chat-link/preview` `api/chat_doors.go` |
| Link this chat | Action | Link your chat, Link this chat | No | No | `settings/link-whatsapp.md` | Written | `route:/link-chat` `api:POST /v1/me/chat-link` |
| This is not mine | Action | Link your chat, This is not mine | No | No | `settings/link-whatsapp.md` | Written | `route:/link-chat` `api:POST /v1/me/chat-link/refuse` |
| "Link your chat to Taskiem", by email | Message | Your email | Your email | No | `settings/link-whatsapp.md` | Written | `api/chat_doors.go` |
| "A chat was linked to your Taskiem account", to your other chat and email | Message | Your email | Your email | WhatsApp or Telegram | `settings/link-whatsapp.md` | Written | `api/chat_doors.go` |
| The email's link works once, for an hour | Limit | Link your chat | No | No | `settings/link-whatsapp.md` | Written | `api/chat_doors.go` `api:POST /v1/me/chat-link` |
| At most 3 linking emails in an hour | Limit | No | No | Tap "I use Taskiem" | `settings/link-whatsapp.md` | Written | `api/chat_doors.go` |
| At most 3 codes in an hour, and 5 wrong tries at one code | Limit | Account, WhatsApp | Settings, Chats you work from, WhatsApp | No | `settings/link-whatsapp.md` | Written | `api:POST /v1/me/whatsapp` `api:POST /v1/me/whatsapp/verify` |
| A chat linked from an email cannot send a sign-in link for 24 hours | Limit | No | No | `sign in` | `settings/link-whatsapp.md` | Written | `api/chat_doors.go` |

## Linking Telegram

Working with Taskiem from Telegram.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Link Telegram | Action | Account, Telegram, Link Telegram, then Start in Telegram | Settings, Chats you work from, Telegram | Press Start in Telegram, or tap "I use Taskiem" and send your email | `settings/link-telegram.md` | Written | `web:pages/Account#Account` `phone:screens/settings_more#TelegramPage` `phone:screens/settings_more#_TelegramPageState` `api:POST /v1/me/telegram` |
| Link another Telegram account | Action | Account, Telegram, Link another account instead | Settings, Chats you work from, Telegram | No | `settings/link-telegram.md` | Written | `web:pages/Account#Account` `phone:screens/settings_more#_TelegramPageState` `api:POST /v1/me/telegram` |
| Unlink Telegram | Action | Account, Telegram, Unlink | Settings, Chats you work from, Telegram, Unlink | No | `settings/link-telegram.md` | Written | `web:pages/Account#Account` `phone:screens/settings_more#_TelegramPageState` `api:DELETE /v1/me/telegram` |
| The Telegram link works once, for 10 minutes | Limit | Account, Telegram | Settings, Chats you work from, Telegram | Telegram | `settings/link-telegram.md` | Written | `api:POST /v1/me/telegram` `api/telegram.go` |
| A Telegram account can be linked to one Taskiem account | Limit | Account, Telegram | Settings, Chats you work from, Telegram | Telegram | `settings/link-telegram.md` | Written | `api/telegram.go` |
| Link Telegram again after 90 days without a message | Action | Account, Telegram, Link again | Settings, Chats you work from, Telegram, Link again | No | `settings/link-telegram.md` | Written | `web:pages/Account#Account` `phone:screens/settings_more#_TelegramPageState` `api/chat_dormant.go` |
| At most 5 Telegram links in an hour | Limit | Account, Telegram | Settings, Chats you work from, Telegram | No | `settings/link-telegram.md` | Written | `api:POST /v1/me/telegram` `api/telegram.go` |

## Linking Slack

Getting approvals in Slack, and working there.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Link Slack | Action | Account, Slack, Link Slack, then Confirm in Slack | Settings, Chats you work from, Slack | Press Confirm in Slack | `settings/link-slack.md` | Written | `web:pages/Account#Account` `phone:screens/settings_more#SlackPage` `phone:screens/settings_more#_SlackPageState` `api:POST /v1/me/slack` |
| Send the Confirm again | Action | Account, Slack | Settings, Chats you work from, Slack | No | `settings/link-slack.md` | Written | `web:pages/Account#Account` `phone:screens/settings_more#_SlackPageState` `api:POST /v1/me/slack` |
| Unlink Slack | Action | Account, Slack, Unlink | Settings, Chats you work from, Slack, Unlink | No | `settings/link-slack.md` | Written | `web:pages/Account#Account` `phone:screens/settings_more#_SlackPageState` `api:DELETE /v1/me/slack` |
| "Is this your Slack account?" | Message | No | No | Slack, with a Confirm button that works for a day | `settings/link-slack.md` | Written | `api/slack.go` `api:POST /v1/me/slack` |

## Your business's profile

What other businesses see of yours in Explore.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Your business in Explore | Screen | Chat, the three dots, Your business in Explore; also Linked businesses | Chats, the three dots, Your business in Explore | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#ProfileScreen` |
| Be found in Explore | Setting | Your business in Explore | Your business in Explore | Type "find us" or "hide us" | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#ProfileScreen` `api:PUT /v1/link-settings` |
| Add or change your logo | Action | Your business in Explore, Logo | Your business in Explore, Your card | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#ProfileScreen` `api:POST /v1/business-profile/logo` |
| Remove your logo | Action | Your business in Explore, Remove logo | Your business in Explore, Remove logo | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#ProfileScreen` `api:DELETE /v1/business-profile/logo` |
| Name | Setting | Your business in Explore | Your business in Explore | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#ProfileScreen` `api:PUT /v1/business-profile` |
| One line about you | Setting | Your business in Explore | Your business in Explore | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#ProfileScreen` `api:PUT /v1/business-profile` |
| Area | Setting | Your business in Explore | Your business in Explore | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#ProfileScreen` `api:PUT /v1/business-profile` |
| About | Setting | Your business in Explore | Your business in Explore | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#ProfileScreen` `api:PUT /v1/business-profile` |
| What you sell | Setting | Your business in Explore | Your business in Explore | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#ProfileScreen` `api:PUT /v1/business-profile` |
| I deliver for other businesses | Setting | Your business in Explore | Your business in Explore | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#ProfileScreen` `api:PUT /v1/business-profile` |
| What you deliver with | Setting | Your business in Explore | Your business in Explore | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#ProfileScreen` `api:PUT /v1/business-profile` |
| Areas you deliver to | Setting | Your business in Explore | Your business in Explore | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#ProfileScreen` `api:PUT /v1/business-profile` |
| Add a photo | Action | Your business in Explore, Photos | Your business in Explore, Photos | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#ProfileScreen` `api:POST /v1/business-profile/gallery` |
| Move a photo earlier or later, or make it the first | Action | Your business in Explore, Photos (one place at a time) | Your business in Explore, a photo | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#_PhotoSheet` `api:PUT /v1/business-profile/gallery/order` |
| Write a photo's caption | Action | Your business in Explore, Photos, Add a caption | Your business in Explore, a photo, Words under it | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#_PhotoSheet` `api:PATCH /v1/business-profile/gallery/{id}` |
| Remove a photo | Action | Your business in Explore, Photos | Your business in Explore, a photo | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#_PhotoSheet` `api:DELETE /v1/business-profile/gallery/{id}` |
| A photo "Not accepted for a public page" | Limit | Your business in Explore, Photos | Your business in Explore, Photos | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#ProfileScreen` |
| At most 12 photos | Limit | Your business in Explore, Photos | Your business in Explore, Photos | No | `settings/business-profile.md` | Written | `api:POST /v1/business-profile/gallery` `engine/links/profile.go` |
| A photo is JPEG, PNG or WebP, at most 10 MB and 25 million pixels | Limit | Your business in Explore, Photos | Your business in Explore, Photos | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `api:POST /v1/business-profile/gallery` `engine/media/image.go` |
| At most 2 kinds under What you sell | Limit | Your business in Explore | Your business in Explore | No | `settings/business-profile.md` | Written | `engine/links/categories.go` `api:PUT /v1/business-profile` |
| Name 80 letters, one line 140, area 80, About 1,000, a caption 120, what you deliver with 40 | Limit | Your business in Explore | Your business in Explore | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `phone:chat/profile_screen#ProfileScreen` `api:PUT /v1/business-profile` |
| At most 20 areas you deliver to | Limit | Your business in Explore | Your business in Explore | No | `settings/business-profile.md` | Written | `web:pages/BusinessProfile#BusinessProfilePage` `api:PUT /v1/business-profile` |
| Others see only the first 8 photos | Limit | Another business's Find a business, and Discover | Another business's Find a business, and Discover | No | `settings/business-profile.md` | Written | `engine/db/migrations/00401_link_explore.sql` `engine/discover/discover.go` |
| Invoices, bills and orders keep the registered name, not the profile's | Limit | No | No | No | `settings/business-profile.md` | Written | `engine/db/migrations/00400_link_profiles.sql` |
| A business's card, as others see it | Screen | A chat, a business named with @ | A chat, a business named with @ | No | `linked/finding-businesses.md` | Written | `web:pages/BusinessCardSheet#BusinessCardSheet` |
| Connect, Withdraw, Accept or Not now, on a business's card | Action | Find a business, or a business named with @ in a chat | Find a business, or a business named with @ in a chat | No | `linked/finding-businesses.md` | Written | `web:pages/BusinessCardSheet#BusinessCardSheet` |

## Customer chats settings

The link customers start a chat from, and how their chats are answered.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Customer chats settings | Screen | Settings, Customer chats | Settings, Customers, Customer chats | No | `orders/customer-chats.md` | Written | `phone:chat/chat_link_page#ChatLinkPage` `web:pages/CustomerChatSettings#YourChatLink` |
| Share your chat link, or copy it | Action | Settings, Customer chats, "Copy the link" or "Copy the words" | Settings, Customers, Customer chats, "Share" or "Copy link" | No | `orders/customer-chats.md` | Written | `phone:chat/chat_link_page#ChatLinkPage` `web:pages/CustomerChatSettings#YourChatLink` |
| Make a new chat link | Action | Settings, Customer chats, "Make a new link" | Settings, Customers, Customer chats, "New link" | No | `orders/customer-chats.md` | Written | `api:POST /v1/customers/chat-link` `phone:chat/chat_link_page#ChatLinkPage` `web:pages/CustomerChatSettings#YourChatLink` |
| Your chat link's QR code | Action | Settings, Customer chats, "Download the QR code" | Settings, Customers, Customer chats, shown to scan; it cannot be saved | No | `orders/customer-chats.md` | Written | `phone:chat/chat_link_page#ChatLinkPage` `web:pages/CustomerChatSettings#YourChatLink` |
| Take chats in the Taskiem app | Setting | Settings, Customer chats, "Customers can start a chat with you" | Settings, Customers, Customer chats, "Take chats in the Taskiem app" | No | `orders/customer-chats.md` | Written | `api:PUT /v1/customers/chat-settings` `phone:chat/chat_link_page#ChatLinkPage` `web:pages/CustomerChatSettings#TakingChats` |
| Offer WhatsApp on your chat link, when you have your own number | Setting | Settings, Customer chats, "Offer WhatsApp on your chat link" | Settings, Customers, Customer chats, "Offer WhatsApp on your chat link" | No | `orders/customer-chats.md` | Written | `api:PUT /v1/customers/chat-settings` `phone:chat/chat_link_page#ChatLinkPage` `web:pages/CustomerChatSettings#TakingChats` |
| Your link at the end of updates | Setting | Settings, Customer chats, "End updates to customers on Taskiem's WhatsApp number with your chat link" | Settings, Customers, Customer chats, "Your link at the end of updates" | No | `orders/customer-chats.md` | Written | `api:PUT /v1/customers/chat-settings` `phone:chat/chat_link_page#ChatLinkPage` `web:pages/CustomerChatSettings#TakingChats` |
| Your shop's chat button: Both, In Taskiem or WhatsApp | Setting | Settings, Customer chats, "On your shop's page" | Settings, Customers, Customer chats, "Your shop's chat button" | No | `orders/customer-chats.md` | Written | `api:PUT /v1/customers/chat-settings` `phone:chat/chat_link_page#ChatLinkPage` `web:pages/CustomerChatSettings#TakingChats` |
| Answer when you're closed | Setting | Settings, Customer chats, "Answer when you are closed", "Your words" | Settings, Customers, Customer chats, "Answer when you're closed", "Your words" | No | `orders/customer-chats.md` | Written | `api:PUT /v1/settings/customer-chats` `phone:chat/chat_link_page#ChatLinkPage` `web:pages/CustomerChatSettings#WhenNobodyAnswers` |
| Send an offer to your customers | Action | Settings, Customer chats, "Send an offer" | Settings, Customers, Customer chats, "Send an offer" | No | `orders/customer-chats.md` | Written | `api:POST /v1/customer-chats/offers` `phone:chat/chat_link_page#SendOffer` `web:pages/CustomerChatSettings#SendOffer` |
| An offer is at most 1,000 letters, and a customer gets at most 2 a week | Limit | Settings, Customer chats, "Send an offer" | Settings, Customers, Customer chats, "Send an offer" | No | `orders/customer-chats.md` | Written | `phone:chat/chat_link_page#SendOffer` `web:pages/CustomerChatSettings#SendOffer` |
| Needs you: a customer waiting 30 minutes | Setting | Settings, Customer chats, "Put a customer waiting 30 minutes on Needs you" | Settings, Customers, Customer chats, "Needs you" | No | `orders/customer-chats.md` | Written | `api:PUT /v1/settings/customer-chats` `phone:chat/chat_link_page#ChatLinkPage` `web:pages/CustomerChatSettings#WhenNobodyAnswers` |
| Tell the owner: a customer waiting 2 hours | Setting | Settings, Customer chats, "Tell the owner when a customer waits 2 hours" | Settings, Customers, Customer chats, "Tell the owner" | No | `orders/customer-chats.md` | Written | `api:PUT /v1/settings/customer-chats` `phone:chat/chat_link_page#ChatLinkPage` `web:pages/CustomerChatSettings#WhenNobodyAnswers` |

## What your business uses

Turning the parts of Taskiem on and off, and what goes with each.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| What your business uses | Screen | Settings, What your business uses (What you use, in a workspace) | No | No | `settings/what-your-business-uses.md` | Written | `route:/settings/areas` `web:pages/Areas#Areas` |
| Online shop, on or off | Setting | Settings, What your business uses | No | No | `settings/what-your-business-uses.md` | Written | `web:pages/Areas#Areas` `api:PUT /v1/settings/areas` |
| Orders, on or off | Setting | Settings, What your business uses | No | No | `settings/what-your-business-uses.md` | Written | `web:pages/Areas#Areas` `api:PUT /v1/settings/areas` |
| Stock, on or off | Setting | Settings, What your business uses | No | No | `settings/what-your-business-uses.md` | Written | `web:pages/Areas#Areas` `api:PUT /v1/settings/areas` |
| Money and invoices, on or off | Setting | Settings, What your business uses | No | No | `settings/what-your-business-uses.md` | Written | `web:pages/Areas#Areas` `api:PUT /v1/settings/areas` |
| Linked businesses, on or off | Setting | Settings, What your business uses | No | No | `settings/what-your-business-uses.md` | Written | `web:pages/Areas#Areas` `api:PUT /v1/settings/areas` |
| Schools, on or off | Setting | Settings, What your business uses; Secrets & settings, Schools | No | No | `settings/what-your-business-uses.md` | Written | `web:pages/Areas#Areas` `api:PUT /v1/settings/areas` `route:/settings` |
| E-commerce, on or off | Setting | Settings, What your business uses | No | No | `settings/what-your-business-uses.md` | Written | `web:pages/Areas#Areas` `api:PUT /v1/settings/areas` |
| Add a Desk manager role, for someone who sees every order on the desk and gives them out | Setting | What your business uses, Turn on E-commerce? | No | No | `settings/what-your-business-uses.md` | Written | `web:pages/Areas#Areas` `api:PUT /v1/settings/areas` |
| Turn off a part workflows still use: Turn off anyway | Action | What your business uses, Turn off? | No | No | `settings/what-your-business-uses.md` | Written | `web:pages/Areas#TurnOff` `api:PUT /v1/settings/areas` |
| A part another one needs cannot be turned off | Limit | Settings, What your business uses | No | No | `settings/what-your-business-uses.md` | Written | `web:pages/Areas#Areas` `engine/areas/areas.go` |
| Only the owner turns parts on and off | Limit | Settings, What your business uses | No | No | `settings/what-your-business-uses.md` | Written | `web:pages/Areas#Areas` `api:PUT /v1/settings/areas` |
| A page that "is not turned on for your business", with Turn it on | Screen | The page of a part that is off | No | No | `settings/what-your-business-uses.md` | Written | `web:pages/Areas#Areas` `api:PUT /v1/settings/areas` |
| What turned on too, because another part needs it | Message | What your business uses, after turning a part on | No | No | `settings/what-your-business-uses.md` | Written | `web:pages/Areas#Areas` `engine/areas/areas.go` |
| Also add a Bursar role, when Schools is turned on | Setting | Secrets & settings, Schools | No | No | `settings/what-your-business-uses.md` | Written | `route:/settings` `api/schools.go` |
| Desk manager and Bursar roles are made only on Enterprise & Regulated | Limit | What your business uses | No | No | `settings/what-your-business-uses.md` | Written | `api/areas.go` `api/schools.go` |
| "This shop is not taking orders at the moment.", while Online shop is off | Message | Your public shop page | The same page | No | `settings/what-your-business-uses.md` | Written | `engine/storefront/store.go` |
| The words of a part that is off are not understood in chat | Limit | No | No | Any word of that part | `settings/what-your-business-uses.md` | Written | `api/chat_actions.go` |

## Your plan and paying for Taskiem

What you pay Taskiem, how to change plan, and what happens when a bill is not paid.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Billing | Screen | Settings, Billing | No | Type "plan", or Your account, Your plan | `settings/billing.md` | Written | `route:/settings/billing` `web:pages/Billing#Billing` `chat:account.plan` |
| See your plan and when it renews | Action | Settings, Billing, Your plan | No | Type "plan" | `settings/billing.md` | Written | `web:pages/Billing#Billing` `chat:account.plan` `api/chat_doors.go` |
| Choose a plan | Action | Settings, Billing, Plans, Choose | No | No | `settings/billing.md` | Written | `web:pages/Billing#Billing` `api:POST /v1/billing/plan` |
| Billed monthly or annually | Setting | Settings, Billing, Plans | No | No | `settings/billing.md` | Written | `web:pages/Billing#Billing` `api:POST /v1/billing/plan` |
| Move up to a bigger plan | Action | Settings, Billing, Plans, Upgrade to | No | No | `settings/billing.md` | Written | `web:pages/Billing#Billing` `api:POST /v1/billing/plan` |
| Move to a smaller plan at the end of the period | Action | Settings, Billing, Plans, Move to | No | No | `settings/billing.md` | Written | `web:pages/Billing#Billing` `api:POST /v1/billing/plan` |
| "This plan is smaller than what you use" | Limit | Settings, Billing, Plans | No | No | `settings/billing.md` | Written | `web:pages/Billing#Billing` `api:POST /v1/billing/plan` |
| Pay an open invoice | Action | Settings, Billing, Pay now | No | Type "pay", or press Pay under "plan" | `settings/billing.md` | Written | `web:pages/Billing#Billing` `api/chat_doors.go` |
| Cancel your subscription | Action | Settings, Billing, Cancel subscription | No | No | `settings/billing.md` | Written | `web:pages/Billing#Billing` `api:POST /v1/billing/cancel` |
| Remove the saved card | Action | Settings, Billing, Remove card | No | No | `settings/billing.md` | Written | `web:pages/Billing#Billing` `api:DELETE /v1/billing/card` |
| The plan needs you | Message | The bar on every page | A line at the bottom of the home | No | `settings/billing.md` | Written | `phone:screens/plan_line#PlanLine` |
| Keep my subscription | Action | Settings, Billing, Keep my subscription | No | No | `settings/billing.md` | Written | `web:pages/Billing#Billing` `api:POST /v1/billing/cancel` |
| Your invoices from Taskiem | Screen | Settings, Billing, Invoices, Open | No | No | `settings/billing.md` | Written | `web:pages/Billing#Billing` |
| How much of your plan you have used | Screen | Settings, Billing, Usage | No | No | `settings/billing.md` | Written | `web:pages/Billing#Billing` |
| Your credit with Taskiem | Screen | Settings, Billing | No | No | `settings/billing.md` | Written | `web:pages/Billing#Billing` |
| The bar about your trial, an unpaid bill or a cancelled plan, for everybody in the business | Message | The top of every page | No | No | `settings/billing.md` | Written | `route:/` `web:pages/Billing#Billing` |
| "Taskiem: payment due for invoice", by email | Message | Your email | Your email | No | `settings/billing.md` | Written | `engine/billing/job.go` |
| "Taskiem: new runs paused for an unpaid invoice", by email | Message | Your email | Your email | No | `settings/billing.md` | Written | `engine/billing/job.go` |
| "Your Taskiem subscription has ended", by email | Message | Your email | Your email | No | `settings/billing.md` | Written | `engine/billing/job.go` |
| A new business is free for 14 days, on Growing Business | Limit | Settings, Billing | No | Type "plan" | `settings/billing.md` | Written | `deploy/plans.yaml` `web:pages/Billing#Billing` |
| Say how a payment went when you come back from the payment page | Message | Settings, Billing | No | No | `settings/billing.md` | Written | `web:pages/Billing#Billing` `api:POST /v1/billing/payments/{reference}/check` |
| Paying people, reports and automatic work stop 7 days after a bill is not paid, and new shop orders after 30 days; withdrawals never stop | Limit | Settings, Billing | No | No | `settings/billing.md` | Written | `deploy/plans.yaml` `engine/billing/job.go` |
| Only people who manage billing can pay or change the plan | Limit | Settings, Billing | No | Type "pay" | `settings/billing.md` | Written | `api:POST /v1/billing/plan` `api/chat_doors.go` |
| Prices do not include VAT, at 7.5% | Limit | Settings, Billing | No | No | `settings/billing.md` | Written | `deploy/plans.yaml` |
| "Payment received: service restored", by email | Message | Your email | Your email | No | `settings/billing.md` | Written | `engine/billing/service.go` |
| The card saved from a payment, charged when the plan renews | Screen | Settings, Billing, Payment method | No | No | `settings/billing.md` | Written | `web:pages/Billing#Billing` |
| The bill as a page to print | Action | Settings, Billing, Invoices, Open | No | No | `settings/billing.md` | Written | `web:pages/Billing#Billing` `engine/billing/service.go` |
| Moving to a bigger plan charges the saved card at once | Limit | Settings, Billing, Plans | No | No | `settings/billing.md` | Written | `engine/billing/change.go` |
| An overdue bill must be paid before the plan can change | Limit | Settings, Billing, Plans | No | No | `settings/billing.md` | Written | `engine/billing/change.go` |
| Pay with another email: "pay" and the email | Action | No | No | Type "pay you@example.com" | `settings/billing.md` | Written | `api/chat_doors.go` |
| At most 5 payment links in 10 minutes | Limit | No | No | Type "pay" | `settings/billing.md` | Written | `api/chat_doors.go` |

## What each plan includes

Every plan, its price, and each thing it limits or adds.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Starter Trader: ₦15,000 a month or ₦150,000 a year | Limit | Settings, Billing, Plans | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `web:pages/Billing#Billing` |
| Growing Business: ₦45,000 a month or ₦450,000 a year | Limit | Settings, Billing, Plans | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `web:pages/Billing#Billing` |
| Enterprise & Regulated: ₦180,000 a month or ₦1,800,000 a year | Limit | Settings, Billing, Plans | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `web:pages/Billing#Billing` |
| Shop, Shop Plus and Business plans | Limit | No | No | No | `settings/plans-and-limits.md` | Waiting: whether any business is still on one of these; they are no longer offered | `deploy/plans.yaml` |
| Your plan's limits, as set for you | Screen | Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `route:/settings` `engine/runtime/limits.go` |
| Limits you reached lately | Screen | Secrets & settings, Plan limits, Reached lately | No | No | `settings/plans-and-limits.md` | Written | `route:/settings` |
| Runs at work at the same moment: 5 on Starter Trader, 25 on Growing Business, no limit on Enterprise | Limit | Settings, Billing; Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| Runs waiting in line: 1,000, 5,000 or 100,000 by plan | Limit | Settings, Billing; Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| Workflows you can keep: 10 on Starter Trader, no limit above it | Limit | Settings, Billing; Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| Steps in one run: 10,000 on Starter Trader, 50,000 on Growing Business | Limit | Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| Runs started in a day or a month, where your plan sets one | Limit | Settings, Billing; Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `engine/runtime/limits.go` |
| Days a finished run's history is kept: 7, 30 or 2,555 by plan | Limit | Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| AI building in a month: 500,000, 2 million or 50 million tokens by plan | Limit | Settings, Billing; Secrets & settings, Plan limits | No | Building in chat | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| WhatsApp template messages in a month: 500, 2,000 or 100,000 by plan | Limit | Settings, Billing; Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| WhatsApp messages past your plan: marketing ones are held back, the rest cost ₦11 each | Limit | Settings, Billing; Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` |
| Text messages to customers in a month: 1,000, no limit on Enterprise | Limit | Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| Voice minutes in a month: 600 on Starter Trader, 1,500 on Growing Business, no limit on Enterprise | Limit | Settings, Voice | The microphone's menu, Voice settings | A voice note past it is not read | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| Data tables: 10 on Starter Trader, 50 on Growing Business, 20 on Enterprise | Limit | Tables | No | Type "new table" | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| Columns in one data table: 50 | Limit | Tables, a table | No | No | `settings/plans-and-limits.md` | Written | `engine/runtime/limits.go` |
| Pages you make: 10 on Starter Trader, 50 on Growing Business, drafts counted | Limit | Pages | Page starters | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| Products and services on your shop page: 2,000, no limit on Enterprise | Limit | Products | Products | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| Online orders and bookings in a month, where your plan sets one | Limit | Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `engine/runtime/limits.go` |
| Follow-ups of order forms left half-filled in a month: 1,000, no limit on Enterprise | Limit | Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| Messages to linked businesses in a day: 1,000, 2,000 on Growing Business, no limit on Enterprise | Limit | Linked businesses | Chats | Messaging a linked business | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| Saved things a business keeps: 5,000, 10,000 or 100,000 by plan | Limit | Settings, Saved | Settings, Saved things | Saving something | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| Websites your shop and forms can sit in: 10 | Limit | Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `engine/runtime/limits.go` |
| Secrets and connections, where your plan sets a limit | Limit | Settings, Billing; Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `engine/runtime/limits.go` |
| Orders or messages arriving each second from other systems | Limit | Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| Largest message another system may send in: 1 MB | Limit | Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `engine/runtime/limits.go` |
| Minutes of your own programs (container steps) in a month: only on Enterprise, 3,000 | Limit | Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/runtime/limits.go` |
| AI building: on every plan | Limit | Settings, Billing, Plans | No | No | `settings/plans-and-limits.md` | Written | `engine/billing/plans.go` `deploy/plans.yaml` |
| Customers pay when they order: on every plan | Limit | Settings, Billing, Plans | No | No | `settings/plans-and-limits.md` | Written | `engine/billing/plans.go` `deploy/plans.yaml` |
| Receiving money through Taskiem: on every plan | Limit | Settings, Billing, Plans | No | No | `settings/plans-and-limits.md` | Written | `engine/billing/plans.go` `deploy/plans.yaml` |
| Workflows kept in Git: from Growing Business | Limit | Settings, Billing, Plans | No | No | `settings/plans-and-limits.md` | Written | `engine/billing/plans.go` `deploy/plans.yaml` |
| Single sign-on: on Enterprise & Regulated | Limit | Settings, Billing, Plans | No | No | `settings/plans-and-limits.md` | Written | `engine/billing/plans.go` `deploy/plans.yaml` |
| Adding and removing people from your company's directory (SCIM): on Enterprise & Regulated | Limit | Settings, Billing, Plans | No | No | `settings/plans-and-limits.md` | Written | `engine/billing/plans.go` `deploy/plans.yaml` |
| Roles of your own: on Enterprise & Regulated | Limit | Settings, Billing, Plans | No | No | `settings/plans-and-limits.md` | Written | `engine/billing/plans.go` `deploy/plans.yaml` |
| Your own encryption key: on Enterprise & Regulated | Limit | Settings, Billing, Plans | No | No | `settings/plans-and-limits.md` | Written | `engine/billing/plans.go` `deploy/plans.yaml` |
| Your own name and colours on Taskiem (white label): on Enterprise & Regulated | Limit | Settings, Billing, Plans | No | No | `settings/plans-and-limits.md` | Written | `engine/billing/plans.go` `deploy/plans.yaml` |
| Taskiem inside your own product (embedded): on Enterprise & Regulated | Limit | Settings, Billing, Plans | No | No | `settings/plans-and-limits.md` | Written | `engine/billing/plans.go` `deploy/plans.yaml` |
| Growing Business free for the first 14 days | Limit | Settings, Billing | No | Type "plan" | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` |
| VAT of 7.5% on top of every price | Limit | Settings, Billing, Plans | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `web:pages/Billing#Billing` |
| AI past the month's tokens on Enterprise is billed: ₦15,000 a million | Limit | No | No | No | `settings/plans-and-limits.md` | Written | `deploy/plans.yaml` `engine/billing/service.go` |
| Your own programs running at the same time: 2 | Limit | Secrets & settings, Plan limits | No | No | `settings/plans-and-limits.md` | Written | `engine/runtime/limits.go` |

## Languages

Choosing the language Taskiem answers you in. The Voice area explains the languages it hears.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Languages Taskiem hears: English, Pidgin, Yorùbá, Hausa, Igbo | Setting | Voice settings, Hearing, Languages | The microphone's menu, Voice settings, Languages, I hear | No | `voice/voice-languages.md` | Written | `api:PUT /v1/languages` `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| I answer in | Setting | Voice settings, Languages, Answers | Voice settings, Languages, And, I answer in | No | `voice/voice-languages.md` | Written | `api:PUT /v1/languages` `web:pages/Voice#VoiceLanguagesPage` `phone:voice/voice_settings#VoiceLanguagesPage` |
| The language customers are told in ("I answer in") | Setting | Settings, Voice, Languages | You, Voice, Languages | No | `orders/what-customers-are-told.md` | Written | `web/src/pages/Voice.tsx` `mobile/lib/voice/voice_settings.dart` `engine/storefront/orders.go` |
| Choose the language Taskiem answers you in | Action | Chat, Taskiem, type "language" and its name | Chats, Taskiem, type "language" and its name | Type "language" and its name, or "account", then Language | `settings/languages.md` | Written | `chat:account.lang` `api/languages.go` |
| See which languages are on | Action | Chat, Taskiem, type "language"; or Settings, Voice, Languages | Chats, Taskiem, type "language"; or You, Voice, Languages | Type "language" | `settings/languages.md` | Written | `chat:account.lang` `api/languages.go` |
| English is always on | Limit | Settings, Voice, Languages | The microphone's menu, Voice settings, Languages | No | `voice/voice-languages.md` | Written | `api/languages.go` `web:pages/Voice#VoiceLanguagesPage` |
| A language in beta: more waits for you to check | Limit | Settings, Voice, Languages | The microphone's menu, Voice settings, Languages | "This translation is a draft" | `voice/voice-languages.md` | Written | `api/languages.go` `phone:voice/voice_settings#VoiceLanguagesPage` |
| Taskiem says it will reply in the language you wrote in | Message | Chat, Taskiem | Chats, Taskiem | WhatsApp, Telegram, Slack or Taskiem's chat | `settings/languages.md` | Written | `api/languages.go` |
| Each chat keeps its own language: the web and the phone app are one, each WhatsApp number and each Telegram another | Limit | Chat, Taskiem | Chats, Taskiem | Type "language" and its name | `settings/languages.md` | Written | `api/languages.go` |
| A language that is not on, or that Taskiem does not have, is refused, with the list of those that are on | Message | Chat, Taskiem | Chats, Taskiem | Type "language" and its name | `settings/languages.md` | Written | `api/languages.go` |
| Say that a translation is a draft nobody has checked yet | Message | Chat, Taskiem | Chats, Taskiem | After choosing a language | `settings/languages.md` | Written | `api/languages.go` |
| The menus and pages of the web and the app, and emails, are in English only | Limit | Every page | Every page | No | `settings/languages.md` | Written | `docs/languages.md` |

## API keys

Letting your other systems use Taskiem.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| API keys | Screen | Team, Members & keys, API keys | No | No | `settings/api-keys.md` | Written | `web:pages/Members#NewKey` |
| Make a new API key | Action | Team, Members & keys, New API key | No | No | `settings/api-keys.md` | Written | `web:pages/Members#NewKey` `api:POST /v1/api-keys` |
| A key's name | Setting | New API key, Name | No | No | `settings/api-keys.md` | Written | `web:pages/Members#NewKey` `api:POST /v1/api-keys` |
| Which environment a key works in: All, prod only or dev only | Setting | New API key, Environment | No | No | `settings/api-keys.md` | Written | `web:pages/Members#NewKey` `api:POST /v1/api-keys` |
| What a key may do | Setting | New API key, Permissions | No | No | `settings/api-keys.md` | Written | `web:pages/Members#NewKey` `api:POST /v1/api-keys` |
| A key cannot do what you cannot do | Limit | New API key, Permissions | No | No | `settings/api-keys.md` | Written | `web:pages/Members#NewKey` `api:POST /v1/api-keys` |
| A key works for 90 days | Limit | Team, Members & keys, API keys (Expires) | No | No | `settings/api-keys.md` | Written | `api:POST /v1/api-keys` `api/auth.go` |
| A key is shown once, when it is made | Limit | API key created | No | No | `settings/api-keys.md` | Written | `web:pages/Members#NewKey` `api:POST /v1/api-keys` |
| Revoke an API key | Action | Team, Members & keys, API keys, Revoke | No | No | `settings/api-keys.md` | Written | `api:DELETE /v1/api-keys/{id}` |
| A key stops when the person who made it leaves, or loses the permission | Limit | Team, Members & keys, API keys | No | No | `settings/api-keys.md` | Written | `api/auth.go` |
| A key cannot approve anything | Limit | No | No | No | `settings/api-keys.md` | Written | `api/approvals.go` |
| Confirm your email before making a key | Limit | New API key | No | No | `settings/api-keys.md` | Written | `api/onboarding.go` `api:POST /v1/api-keys` |

## Encryption keys

The key your business's data is locked with, and using a key of your own.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Encryption keys | Screen | Settings, Encryption keys | No | No | `settings/encryption-keys.md` | Written | `route:/settings/keys` |
| Change the main key | Action | Settings, Encryption keys, Change the main key | No | No | `settings/encryption-keys.md` | Written | `api:POST /v1/keys/rotate` `route:/settings/keys` |
| Bring your own key | Action | Settings, Encryption keys, Bring your own key, Verify and use this key | No | No | `settings/encryption-keys.md` | Written | `web:pages/Keys#Onboard` `web:pages/Keys#Inputs` `api:PUT /v1/keys/byok` |
| Key service | Setting | Settings, Encryption keys, Bring your own key | No | No | `settings/encryption-keys.md` | Written | `web:pages/Keys#Onboard` `api:PUT /v1/keys/byok` |
| Sign in with: a token or AppRole | Setting | Settings, Encryption keys, Bring your own key | No | No | `settings/encryption-keys.md` | Written | `web:pages/Keys#Onboard` `web:pages/Keys#Inputs` `api:PUT /v1/keys/byok` |
| Check your own key works | Action | Settings, Encryption keys, Check now | No | No | `settings/encryption-keys.md` | Written | `api:POST /v1/keys/byok/check` `route:/settings/keys` |
| Replace credentials | Action | Settings, Encryption keys, Replace credentials, Verify and save | No | No | `settings/encryption-keys.md` | Written | `web:pages/Keys#Credentials` `web:pages/Keys#Inputs` `api:PUT /v1/keys/byok/credentials` |
| Return to Taskiem's key | Action | Settings, Encryption keys, Return to Taskiem's key | No | No | `settings/encryption-keys.md` | Written | `api:DELETE /v1/keys/byok` `route:/settings/keys` |
| Your own key needs Enterprise & Regulated | Limit | Settings, Encryption keys | No | No | `settings/encryption-keys.md` | Written | `web:pages/Keys#Onboard` `engine/billing/plans.go` |

## Single sign-on

People signing in with your company's own accounts, and being added and removed by your company's directory.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Single sign-on | Screen | Team, Members & keys, Single sign-on | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#SingleSignOn` |
| Add an identity provider | Action | Team, Members & keys, Single sign-on, Add identity provider | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#AddSSO` `api:POST /v1/sso` |
| Protocol: OpenID Connect or SAML 2.0 | Setting | Add identity provider | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#AddSSO` `api:POST /v1/sso` |
| Issuer URL, Client ID and Client secret | Setting | Add identity provider, OpenID Connect | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#AddSSO` `api:POST /v1/sso` |
| Identity provider metadata (XML) | Setting | Add identity provider, SAML 2.0 | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#AddSSO` `api:POST /v1/sso` `api:POST /v1/auth/sso/saml/acs` |
| Groups claim, or Groups attribute | Setting | Add identity provider | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#AddSSO` `api:POST /v1/sso` |
| Default roles for everyone who signs in | Setting | Add identity provider, Default roles | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#AddSSO` `api:POST /v1/sso` |
| Group mapping: which roles each group gets | Setting | Add identity provider, Group mapping | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#AddSSO` `api:POST /v1/sso` |
| Add a domain | Action | Team, Members & keys, Single sign-on, Add a domain | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#SingleSignOn` `api:POST /v1/sso/{id}/domains` |
| Verify a domain | Action | Team, Members & keys, Single sign-on, Verify | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#SingleSignOn` `api:POST /v1/sso/domains/{domain}/verify` |
| Enforce | Setting | Team, Members & keys, Single sign-on | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#SingleSignOn` `api:PUT /v1/sso/{id}` |
| Create members on first sign-in | Setting | Team, Members & keys, Single sign-on | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#SingleSignOn` `api:PUT /v1/sso/{id}` |
| Turn a provider off or on | Action | Team, Members & keys, Single sign-on, Disable or Enable | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#SingleSignOn` `api:PUT /v1/sso/{id}` |
| Approve for owners | Action | Team, Members & keys, Single sign-on, Approve for owners | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#SingleSignOn` `api:PUT /v1/sso/{id}` |
| Only an owner adds providers and verifies domains | Limit | Team, Members & keys, Single sign-on | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#SingleSignOn` `api:POST /v1/sso` |
| "Your organisation signs in with its own company account" | Message | No | No | The answer to "sign in" | `settings/single-sign-on.md` | Written | `api/chat_signin.go` |
| Provisioning (SCIM) | Screen | Team, Members & keys, Provisioning (SCIM) | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#Provisioning` |
| Create SCIM token | Action | Team, Members & keys, Provisioning (SCIM), Create SCIM token | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#Provisioning` `api:POST /v1/api-keys` |
| Default roles for people your directory adds | Setting | Team, Members & keys, Provisioning (SCIM), Edit roles | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#Provisioning` `api:PUT /v1/scim` |
| Roles your directory's groups give | Setting | Team, Members & keys, Provisioning (SCIM), Edit roles, Group mapping | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#Provisioning` `api:PUT /v1/scim` |
| A SCIM token is shown once and lasts a year | Limit | Team, Members & keys, Provisioning (SCIM) | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#Provisioning` `api:POST /v1/api-keys` |
| Single sign-on does not work in the phone app | Limit | No | "Opens on the web, with your company's sign-in" | No | `settings/single-sign-on.md` | Written | `mobile/lib/screens/switcher.dart` |
| Change or delete an identity provider, or remove a domain | Action | No | No | No | `settings/single-sign-on.md` | Written | `web:pages/Members#SingleSignOn` |

## Your own WhatsApp number

Messaging your customers from your business's own WhatsApp number.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| WhatsApp number | Screen | Secrets & settings, WhatsApp number | No | No | `settings/whatsapp-number.md` | Written | `web:pages/WhatsAppNumber#WhatsAppNumber` `route:/settings` |
| Connect your WhatsApp number (only an owner, on your own Meta app) | Action | Secrets & settings, WhatsApp number, Connect | No | No | `settings/whatsapp-number.md` | Written | `web:pages/WhatsAppNumber#WhatsAppNumber` `api:PUT /v1/whatsapp/number` |
| Phone number id, WhatsApp Business Account id and System user access token | Setting | Secrets & settings, WhatsApp number | No | No | `settings/whatsapp-number.md` | Written | `web:pages/WhatsAppNumber#WhatsAppNumber` `api:PUT /v1/whatsapp/number` |
| The number is on our own Meta app | Setting | Secrets & settings, WhatsApp number | No | No | `settings/whatsapp-number.md` | Written | `web:pages/WhatsAppNumber#WhatsAppNumber` `api:PUT /v1/whatsapp/number` |
| App secret and Verify token, for your own Meta app | Setting | Secrets & settings, WhatsApp number | No | No | `settings/whatsapp-number.md` | Written | `web:pages/WhatsAppNumber#WhatsAppNumber` `api:PUT /v1/whatsapp/number` |
| A verify token has at least 16 characters | Limit | Secrets & settings, WhatsApp number | No | No | `settings/whatsapp-number.md` | Written | `web:pages/WhatsAppNumber#WhatsAppNumber` `api:PUT /v1/whatsapp/number` |
| Disconnect your WhatsApp number | Action | Secrets & settings, WhatsApp number, Disconnect | No | No | `settings/whatsapp-number.md` | Written | `web:pages/WhatsAppNumber#WhatsAppNumber` `api:DELETE /v1/whatsapp/number` |
| See if WhatsApp has accepted your message templates | Action | Secrets & settings, WhatsApp number, Templates, Check now | No | No | `settings/whatsapp-number.md` | Written | `web:pages/WhatsAppNumber#WhatsAppNumber` `api:POST /v1/whatsapp/number/templates/check` |
| Send a template to WhatsApp to accept | Action | Secrets & settings, WhatsApp number, Templates, Submit | No | No | `settings/whatsapp-number.md` | Written | `web:pages/WhatsAppNumber#WhatsAppNumber` `api:POST /v1/whatsapp/number/templates/{name}/submit` |
| Your menu for customers (a customer writes `menu`; no choice on this page) | Screen | Secrets & settings, WhatsApp number, Your menu for customers | No | `menu`, for a customer | `settings/whatsapp-number.md` | Written | `web:pages/WhatsAppNumber#WhatsAppNumber` `route:/settings` |
| WhatsApp templates sent this month | Screen | Secrets & settings, Plan limits | No | No | `settings/whatsapp-number.md` | Written | `route:/settings` |
| People you message: the link to share so they get your updates | Action | Settings, Secrets & settings, People you message, Copy or "Share on WhatsApp" | No | No | `chat/people-you-message.md` | Written | `web/src/pages/PeopleYouMessage.tsx` `route:/settings` |
| Remove someone from People you message | Action | Settings, Secrets & settings, People you message, Remove | No | No | `chat/people-you-message.md` | Written | `web/src/pages/PeopleYouMessage.tsx` `route:/settings` |
| Send a failed WhatsApp message again | Action | No | No | No | `settings/whatsapp-number.md` | Written | `api:POST /v1/whatsapp/outbox/{id}/retry` |

## Inviting a Taskiem field agent

Letting a Taskiem agent set up your page, or come back to help, and stopping them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Field agents who have worked on your business | Screen | Team, Members & keys, Field agents | No | No | `settings/taskiem-agents.md` | Written | `web:pages/AgentVisits#InviteAgent` |
| Agree that an agent sets up your business | Action | No | No | Send "AGREE" and the code on the agent's screen | `settings/taskiem-agents.md` | Written | `api/agents.go` |
| Share your number to agree, on Telegram | Action | No | No | Tap "Share my number" | `settings/taskiem-agents.md` | Written | `api/agents.go` |
| Invite an agent back | Action | Team, Members & keys, Field agents, Invite | No | No | `settings/taskiem-agents.md` | Written | `web:pages/AgentVisits#InviteAgent` `api:POST /v1/agent-visits` |
| Agent's code | Setting | Invite an agent back | No | No | `settings/taskiem-agents.md` | Written | `web:pages/AgentVisits#InviteAgent` `api:POST /v1/agent-visits` |
| Hours the agent may work: 1 to 8, 2 unless you change it | Limit | Invite an agent back, Hours | No | No | `settings/taskiem-agents.md` | Written | `web:pages/AgentVisits#InviteAgent` `api:POST /v1/agent-visits` |
| End an agent's visit | Action | Team, Members & keys, Field agents, End | No | Type "STOP AGENT" | `settings/taskiem-agents.md` | Written | `api:POST /v1/agent-visits/{id}/end` `web:pages/AgentVisits#InviteAgent` `api/agents.go` |
| After you agree, the agent has 24 hours | Limit | No | No | Send "AGREE" and the code | `settings/taskiem-agents.md` | Written | `api/agents.go` |
| The agent's code to agree works for 30 minutes | Limit | No | No | Send "AGREE" and the code | `settings/taskiem-agents.md` | Written | `api/agents.go` |
| Five wrong codes lock it until the agent makes a new one | Limit | No | No | Send "AGREE" and the code | `settings/taskiem-agents.md` | Written | `api/agents.go` |
| "The page of your business is live", when the agent finishes | Message | No | No | WhatsApp or Telegram | `settings/taskiem-agents.md` | Written | `api/agents.go` |
| What an agent may see and change during a visit: the page and its tables, not the Money log | Limit | Tables, for the agent | No | No | `settings/taskiem-agents.md` | Written | `api/agents.go` |
| Only an owner or an admin sees, invites and ends agents | Limit | Team, Members & keys, Field agents | No | No | `settings/taskiem-agents.md` | Written | `api/server.go` |
| STOP AGENT ends every agent on all the businesses you own; not on Slack | Limit | No | No | WhatsApp, Telegram or the Taskiem chat, "STOP AGENT" | `settings/taskiem-agents.md` | Written | `api/agents.go` |
| Publishing ends the agent's time after a sign-up, not a support visit | Limit | Storefront, Publish | No | No | `settings/taskiem-agents.md` | Written | `api/storefront.go` |

## Settings for the whole business

Switches the owner and administrators set for everyone.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Settings | Screen | Settings, Secrets & settings | Settings | No | `settings/business-settings.md` | Written | `route:/settings` `phone:screens/settings_more#SettingsPage` |
| Show the technical parts (Advanced) | Setting | Secrets & settings, Advanced | No | No | `settings/business-settings.md` | Written | `web:pages/Settings#AdvancedSwitch` `api:PUT /v1/settings/advanced` |
| Name a business to message it | Setting | Secrets & settings, Chat tools | Settings, For everyone here, Chat tools | No | `settings/business-settings.md` | Written | `web:pages/Settings#ChatToolsSwitch` `phone:screens/settings_more#_EveryoneSectionState` `api:PUT /v1/settings/chat-tools` |
| Read handwriting with AI | Setting | Secrets & settings, Reading photos | Settings, For everyone here, Read handwriting with AI | No | `settings/business-settings.md` | Written | `phone:screens/settings_more#_EveryoneSectionState` `route:/settings` |
| For everyone here: what the business has set, shown On or Off to those who cannot change it | Screen | No | Settings, For everyone here | No | `settings/business-settings.md` | Written | `phone:screens/settings_more#_EveryoneSectionState` |
| Only an owner changes Read handwriting with AI | Limit | Secrets & settings, Reading photos | Settings, For everyone here | No | `settings/business-settings.md` | Written | `api/photo_ai.go` |
| Owners and admins change Chat tools and Advanced | Limit | Secrets & settings | Settings, For everyone here | No | `settings/business-settings.md` | Written | `api/server.go` |
| How your public pages look: theme, colour, logo and cover photo | Setting | Storefront, "Look" | No | No | `shop/look.md` | Written | `api:PUT /v1/settings/brand` `web:pages/Look#LookEditor` |
| See your public pages in the new look before saving | Action | Storefront, "Look", the preview | No | No | `shop/look.md` | Written | `api:POST /v1/settings/brand/preview` `web:pages/Look#LookEditor` |
| Add a ready-made page (page starters) | Action | Pages, From a starter | All pages, From a starter | No | `building/make-a-page.md` | Written | `api:POST /v1/page-starters/{id}/install` `web:pages/PageStarters#StartersModal` `phone:chat/page_starters#PageStartersPage` |
| Its short name, asked for when the page's name is a word the chat uses | Setting | Pages, New page | No | No | `building/make-a-page.md` | Written | `web:pages/Pages#NewPage` `engine/pages/check.go` |
| A row that turns something on or off in a chat tool's form, such as Show on your storefront | Setting | Chat, a tool's form | No | No | `chat/tools.md` | Written | `web:pages/ChatToolForms#Switch` |
| Run a menu's action with its answers | Action | You, Taskiem, a menu, its row, then the form's button | Chats on You, Taskiem, a menu, its row | No | `chat/taskiem-on-you.md` | Written | `api:POST /v1/me/chat/actions/{id}/run` `phone:chat/you_taskiem#YouTaskiemScreen` |

## Settings for workflows

What the business's workflows use and the checks on them. The Building area explains them.

| Thing | Kind | Web | Phone | Chat | Page | Status | Found at |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Choose the environment you are looking at | Setting | Secrets & settings, the environment list | No | No | `building/environments.md` | Written | `web:pages/Settings#Environments` `web:environments#EnvSelect` |
| Environments: which take new versions, and which are promoted to | Setting | Secrets & settings, Environments | No | No | `building/environments.md` | Written | `web:pages/Settings#Environments` `api:PUT /v1/environments/{env}` |
| New environment | Action | Secrets & settings, Environments, Add | No | No | `building/environments.md` | Written | `web:pages/Settings#Environments` `api:POST /v1/environments` |
| Set or change a secret | Action | Secrets & settings, Secrets, Set secret | No | No | `building/secrets-and-variables.md` | Written | `web:pages/Settings#Secrets` `api:PUT /v1/secrets/{env}/{name}` |
| Delete a secret | Action | Secrets & settings, Secrets, Delete | No | No | `building/secrets-and-variables.md` | Written | `web:pages/Settings#Secrets` `api:DELETE /v1/secrets/{env}/{name}` |
| Settings your workflows read | Setting | Secrets & settings, Settings your workflows read, Set variable | No | No | `building/secrets-and-variables.md` | Written | `web:pages/Settings#Variables` `api:PUT /v1/variables/{env}/{name}` |
| Allowed hosts: where workflows may send requests | Setting | Secrets & settings, Allowed hosts, Allow host, with the technical parts on | No | No | `building/workflow-settings.md` | Written | `api:POST /v1/egress` `route:/settings` |
| Remove an allowed host | Action | Secrets & settings, Allowed hosts, Remove, with the technical parts on | No | No | `building/workflow-settings.md` | Written | `route:/settings` `api:DELETE /v1/egress/{env}/{host}` |
| Connect a Git repository | Action | Secrets & settings, Git, Connect | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Git mode: Platform-led or Git-led | Setting | Secrets & settings, Git, Mode | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Git host, repository, branch and folders | Setting | Secrets & settings, Git | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:PUT /v1/git/{env}` |
| Deploy from Git now | Action | Secrets & settings, Git, Deploy now | No | No | `building/git.md` | Waiting: a repository to connect to in the demo | `web:pages/Settings#Git` `api:POST /v1/git/{env}/sync` |
| Disconnect Git | Action | Secrets & settings, Git, Disconnect | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:DELETE /v1/git/{env}` |
| Approve, reject or take back a Git-led connection that waits | Action | Secrets & settings, Git | No | No | `building/git.md` | Written | `web:pages/Settings#Git` `api:POST /v1/git/{env}/approve` `api:POST /v1/git/{env}/reject` |
| Publishing a workflow needs a second publisher, in every environment | Setting | Secrets & settings, Four-eyes | No | No | `building/two-person-rules.md` | Written | `web:pages/Settings#Governance` `api:PUT /v1/governance` |
| Or only in these environments | Setting | Secrets & settings, Four-eyes | No | No | `building/two-person-rules.md` | Written | `web:pages/Settings#Governance` `api:PUT /v1/governance` |
| A new approval policy version needs a second person | Setting | Secrets & settings, Four-eyes | No | No | `building/two-person-rules.md` | Written | `web:pages/Settings#Governance` `api:PUT /v1/governance` |
| Let workflows ask the AI model | Setting | Secrets & settings, AI steps | No | No | `building/two-person-rules.md` | Written | `web:pages/Settings#Governance` `route:/settings` |
| How long finished runs are kept | Setting | Secrets & settings, Save retention | No | No | `building/two-person-rules.md` | Written | `web:pages/Settings#Governance` `route:/settings` |
| Take back a request to publish | Action | Approvals, Publishing to review, Take back | No | No | `building/two-person-rules.md` | Written | `web/src/pages/Approvals.tsx` `api/governance.go` |
| Those who may publish are told that a version waits; the one who asked is told the answer | Message | The bell | No | WhatsApp or Telegram, else email, as they chose | `building/two-person-rules.md` | Written | `api/second_person.go` |
| USSD channels: a service code customers dial | Setting | Secrets & settings, USSD channels | No | No | `building/ussd.md` | Written | `web:pages/USSDChannels#NewChannel` `web:pages/USSDChannels#ChannelRow` `api:PUT /v1/ussd/channels/{provider}` |
