# Design session: 2026-12-30

Autumn and Arturo. The 2026-12-28 mockups stay retired; this is the first set drawn from the session.

- `add-gesture.html`: four phone frames. Ask, added with a weight, it asks first (interview), your task.
- `dashboard.html`: three phone frames. Mood check-in on open, a quiet day, arrange widgets.
- `goals.html`: two phone frames. A yearly goal and the monthly check-in.
- `kinds.html`: three phone frames. To-dos, habits and last done, each in its own fun look.
- `settings.html`: one phone frame. Appearance, the assistant, notifications, models and cost, data.
- `more.html`: five phone frames. A busy day, a task's detail, delete confirm, a notification, the
  goals index.
- `explorer.html`: one interactive page to click through every phone screen and the three desktop
  screens, in light or dark, with live mood slider, ticks, toggles, the add flow, task detail and a
  desktop add modal.

Each page shows every frame in both themes: **light** (Arturo's pick) and **dark** (Autumn's). The dark
frames are copies of the light ones with the other theme's variables. Open the files in a browser; the
fonts come from Google Fonts. The desktop screens (1280 by 800) live in `explorer.html`: Today
overview, a yearly goal and the monthly check-in, with a dark right rail that carries over from Orra.

The look takes after the Orra dashboard by Vlad Polishchuk (seen on `@theuinspo`): calm grey cards and
chips, a bold mixed-weight headline, two gradient stat cards for the headline things, status rows with
weights. Further references from Arturo's list, taken for the vibes: `@soni.axion` (Sonia Tkachuk, Axion
studio), the Nov 29 reel "solid design looks sleek in both light and dark modes" (a calm finance
dashboard with big hero numbers and an Appearance light/dark toggle, matching both themes); Auré by
`@hyperactive_design` (a soft "at a glance" greeting, stat chips, a Needs Attention panel and an
insight nudge); and the KANAL-Centre Pompidou site by `@base_design` (colour-block bands, huge type, a
live date and green and red "open now" dots). The reference images are not committed.

- `navigation.html`: the four navigation options drawn after both said the bottom tab bar felt
  strange: A menu drawer, B top chips, C title switcher, D floating dock, plus two ways to put a
  round Mood button at the bottom. They picked D (the floating dock) with a Mood button.

## What they said, before drawing

- **Autonomy.** Interview style like Lattice's Fireside editor: a text box asks what you want to get
  done, you talk, it asks short follow-ups, and it arranges your own words. It suggests and never acts.
- **Add gesture.** Press enter and it adds the task; a decision model decides whether more information
  is needed. If so it opens the interview, otherwise it saves straight away. Details can always be
  added later from the task. (Arturo, Autumn)
- **Weight.** Every task gets an artificial weight for how intense or time sensitive it is, guessed
  and adjustable, suggested and never forced, tunable over time, toggleable. (Arturo)
- **Kinds.** To-dos, habits and last done look different, and the more fun the better. (Autumn)
- **Goals.** Yearly goals (OKR style) with a timeline, steps, and a log of "I did a thing". A goal can
  carry a loop of activities, one leading into the next and back, rather than a streak. (Arturo)
  Goal boards for coding projects and day-to-day chores belong here too. (Autumn)
- **Dashboard.** Opens with the most pertinent information right now. A quiet day is simple and chill.
  Movable widgets, added from inside the UI, pinned items for urgent things, first things first like
  drink water and brush teeth. (Arturo)
- **Monthly check-in.** Like the receipts in the Chick-fil-A app: see what you actually got done.
  (Arturo)
- **Motivation.** Notification is welcome when it makes you feel good about yourself. No progress bars
  on life goals: people and goals change, and scoring progress feels intrusive. (Arturo, Autumn)
- **Mood check-in.** Open the app, rate 1 to 5 with half steps, optional. A better mood surfaces easy
  things; the history is a wellbeing data point. (Autumn, with Arturo)
- **Privacy, cost, offline.** Everything may go to the model provider; $5 a month per key and model
  features pause at the cap; the app always works by hand and typed text is kept if the model is down.

## What is made up

All screens use stand-ins. `Post the parcel` stands in for an urgent pinned item (Arturo's real one is
not written down here). `Renew the car registration`, `Ring the dentist`, `Call the plumber`,
`Sort the photo box`, `Water the plants`, `Stretch`, `Bake more bread this year`, `Try a new loaf`
and `Bake it again` are also stand-ins with the same shape as real things. No real task, place, time
or goal from the session is written down here.

## Comments on these mockups

- Autumn, on the first three pages: "that looks clean as hell".
- Autumn, on the mood check-in: it should be a slider, not a series of buttons. (Drawn as a slider in
  `dashboard.html` and the explorer, 1 to 5 with half steps.)
- Autumn, on the slider version: "that one looks amazing".
- Autumn: asked for desktop mockups and one big interactive explorer to click through everything.
- Autumn: icons can come from Lucide, so the mockups use Lucide icons and the new app icon (decision 42)
  as the brand mark.
- Autumn: the Mood button should sit at the right end of the dock, and its face should start
  blank (no mouth), smile for a good rating and frown for a low one (decision 48). The mood check-in
  now shows a big face that updates live while sliding.
- Autumn: asked for full navigation around the app (no way to reach settings before) and for the mood
  check-in to be re-summonable on demand. First tried a 4-tab bottom bar; both said it felt strange,
  so four options were drawn in `navigation.html` and they picked the floating dock (decision 45)
  with a round Mood button in it, plus the mood chip opening the check-in again (decision 46).
  Settings gear sits in each main header; widget headers open their full pages; To-dos carries the
  To-dos/Habits/Last done switch; the desktop keeps its rail with Settings.
- Arturo: a way to theme the app with an accent color. Settings now has Accent color swatches (Ink by
  default, plus Indigo, Violet, Teal, Coral, Amber); the explorer applies it live to primary actions,
  active tabs and toggles (decision 47).

Waiting on Arturo's comments. Add them here as they come in, with who said them.
