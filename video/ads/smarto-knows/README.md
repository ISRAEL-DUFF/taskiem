# Ad: "Smarto" (one name, everything)

An 83-second vertical ad (1080 x 1920, 60 frames a second, with voice, music
and sounds). The star is **Smarto**; `@ade` is only its example, small under
it. It fills one Smarto, then uses it four ways, each from the first letter to
done. (Paying alone, in 46 seconds: `../smarto`.)

| Time | What is seen | What is said |
| --- | --- | --- |
| 0–11.5 | Account, Phone, Address and Email tiles, lost among chats | Somebody's account number? Buried in your chats. … All over the place! On Taskiem, meet… |
| 11.5–16 | On the music's drop they meet and become **Smarto** | SMARTO! One name, that holds everything. |
| 16–30 | `save ade: 08031234567, ade@…`, Save; `save ade: 12 Allen Avenue, Ikeja`, Save | Save the phone and the email. Add the address. All under one name. |
| 30–46 | `send 20k to @ade for groceries`; which account; `gtb`; Check and pay; PIN; Transfer successful | Now, send twenty K to Ade. Two accounts? Smarto asks you which. Check it. Your PIN. And it's sent! |
| 46–57.7 | `recharge N500 MTN airtime to @ade`; his MTN line; PIN; Bought | Recharge Ade. Smarto picks the MTN line. Airtime, done! |
| 57.7–67 | `buy 2 bags of rice from @Mama Nkechi Foods, deliver to @ade`; his address; Yes; Sent | Buy rice, deliver to Ade. Smarto fills in the address. Say yes, and it's ordered! |
| 67–76 | `invoice @ade 50k for cleaning services`; his email; Yes, run it; Sent | Invoice Ade. Smarto finds the email. Invoice, sent! |
| 76–83 | The end card, taskiem.ng | One Smarto. It knows what you mean. Start with Taskiem. |

## What is real

Every phone screen is the app itself, filmed by
`mobile/test/film_ad_smarto_knows_test.dart`. Taskiem's answers are what the
server gave to these very messages, in this order, in a test world (bank
names, references and balances apart). The people, numbers and amounts are
made up. The four tiles, the bar at the top and the chat bubbles of the first
ten seconds are drawn for the ad and are not screens of the app.

Things the words must keep to:

- `@ade` had his two bank accounts before the film starts.
- The phone and the email are saved **in one message**, as one person. Saved
  as two, `invoice @ade` first asks which of the two.
- The rice had been bought from this supplier once before; the first time,
  Taskiem also asks how to treat the item.
- With two accounts that fit, Taskiem always asks which.
- Not in the film, because the built-in readers learned them after it was made:
  "deliver 2 bags of rice to @ade" (no supplier), "recharge @ade N500 MTN
  airtime" and "send a 50k invoice to @ade for ...".

## Making it again

`timeline.py` holds every time in the ad. The renderer, mixer and finisher are
the first ad's, given this folder.

```
VIDEO_RATIO=3 VIDEO_DIR=$W/films flutter test test/film_ad_smarto_knows_test.dart   # in mobile/
python3 ../smarto/screens.py $W/films $W/screens ad-knows- make money airtime rice invoice
python3 timeline.py
node ../smarto/render.mjs $W/screens $W/frames --ad .        # --stills 1.2,5,cover to look first
python3 ../smarto/mix.py audio $W/mix.wav .
python3 ../smarto/finish.py $W/frames $W/mix.wav smarto.mp4 .
```

The voice is ElevenLabs' "Ifeoma - Bold Nigerian Ads" (`eleven_v4`), an AI
voice. The music and four sounds are the first ad's; `loops` in `timeline.py`
plays 32 beats twice more, and `muffle` sends it to the next room while a
payment is checked.
