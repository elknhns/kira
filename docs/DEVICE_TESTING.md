# Real-device testing

Lab numbers (Lighthouse with 4× CPU throttling, INP in CI) approximate a budget phone; they do not measure one. This page is the checklist for testing Kira on real phones, and the place where the results are recorded.

**Target:** `https://kira-nine-cyan.vercel.app` (production), on mobile data or ordinary Wi-Fi, not a dev machine's network.

## Devices

| Device | Class | OS / browser | Tested on | By |
|---|---|---|---|---|
| _(e.g. Samsung Galaxy A15)_ | Mid-range Android (~Rp2–3 jt) | Android _, Chrome _ | _pending_ | |
| _(e.g. iPhone 12 or newer)_ | iPhone | iOS _, Safari | _pending_ | |

A mid-range Android phone matters most: it is what most of Kira's audience uses, and it is where the WebAssembly engine and charts are slowest.

## Checklist

Each item: ✅ works, ⚠️ works with a problem (describe it), ❌ broken.

### Load and layout
- [ ] Home opens from a cold start (close the browser first) and shows net worth without a layout jump.
- [ ] No horizontal scroll on any page (`/en`, `/en/accounts`, `/en/simulate`, `/en/budget`, `/en/assistant`, `/en/about`).
- [ ] The bottom navigation is not hidden behind the browser's own bar or the home indicator (safe area).
- [ ] Text is readable without zooming; buttons are easy to tap with a thumb.
- [ ] Rotating to landscape and back keeps the layout intact.

### Simulator (WebAssembly)
- [ ] The chart appears within ~2 s of opening `/en/simulate` on mobile data.
- [ ] Dragging the *Monthly savings* slider moves the chart smoothly, with no visible lag.
- [ ] Turning on *Buy a home* and *Market drops 30%* updates the chart and the Monte Carlo chances.
- [ ] *Share* opens the phone's share sheet (or copies the link), and the link reopens the same scenario.

### Ask Kira
- [ ] The on-screen keyboard does not cover the input or the *Send* button.
- [ ] The answer streams in, and the chart card renders and can be scrolled.

### Everything else
- [ ] Theme toggle: system → light → dark; dark mode follows the phone's setting on *system*.
- [ ] Language switch keeps you on the same page.
- [ ] *Send feedback* opens the dialog, the keyboard does not cover *Send*, and the thank-you message appears.
- [ ] Screen reader smoke test (TalkBack or VoiceOver): the home page's net worth and the bottom navigation are announced sensibly.

## Measuring on Android (optional, 10 minutes)

1. On the phone: *Settings → About phone →* tap *Build number* seven times, then turn on *Developer options → USB debugging*.
2. Connect it by USB, open `chrome://inspect` in desktop Chrome and choose *inspect* under the Kira tab.
3. In DevTools, open the **Performance** panel and look at the live **INP** and **LCP** while you use the slider and reload the home page.

## Results

| Measurement | Mid-range Android | iPhone | Lab (CI) |
|---|---|---|---|
| Home LCP | _pending_ | _pending_ | ~0.9 s |
| Simulator slider INP | _pending_ | _pending_ | 32–48 ms |
| Time to first chart on `/en/simulate` | _pending_ | _pending_ | |

### Problems found

| # | Where | Problem | Fix |
|---|---|---|---|
| 1 | Ask Kira, feedback dialog | Focusing the text field zoomed the page in (iOS Safari zooms into inputs with a font size under 16 px). | Text fields use 16 px on mobile (`text-base md:text-sm`). The viewport still allows pinch-zoom. |
| 2 | Ask Kira | Chat content showed through a strip between the sticky input and the bottom navigation while scrolling. | A background layer under the sticky composer now covers the gap down to the navigation. |
