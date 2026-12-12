const README_URL = "https://github.com/cjbent/concepts-of-proof/blob/main/remote-access/Overlord/README.md";

let onboardingVisible = false;

export function showOnboardingIfNeeded(user) {
  if (!user?.needsOnboarding || onboardingVisible) return;

  onboardingVisible = true;

  const previousBodyOverflow = document.body.style.overflow;
  const style = document.createElement("style");

  style.textContent = `
    .account-onboarding {
      position: fixed;
      inset: 0;
      z-index: 10000;
      display: grid;
      place-items: center;
      padding: 1.25rem;
      background: rgba(2, 6, 23, .88);
      backdrop-filter: blur(10px);
    }
    .account-onboarding__panel {
      width: min(100%, 42rem);
      overflow: hidden;
      border: 1px solid rgba(71, 85, 105, .8);
      border-radius: 1rem;
      background: #0f172a;
      color: #e2e8f0;
      box-shadow: 0 24px 80px rgba(0, 0, 0, .55);
    }
    .account-onboarding__hero {
      padding: 2rem 2rem 1.25rem;
      text-align: center;
      background: radial-gradient(circle at top, rgba(14, 165, 233, .2), transparent 65%);
    }
    .account-onboarding__icon {
      display: grid;
      place-items: center;
      width: 3.5rem;
      height: 3.5rem;
      margin: 0 auto 1rem;
      border: 1px solid rgba(56, 189, 248, .4);
      border-radius: .9rem;
      background: rgba(14, 165, 233, .12);
      color: #38bdf8;
      font-size: 1.5rem;
    }
    .account-onboarding h1 {
      margin: 0;
      color: #f8fafc;
      font-size: 1.65rem;
      line-height: 1.2;
      font-weight: 700;
    }
    .account-onboarding__intro {
      margin: .65rem auto 0;
      max-width: 33rem;
      color: #94a3b8;
      line-height: 1.55;
    }
    .account-onboarding__content {
      padding: .5rem 2rem 1.25rem;
    }
    .account-onboarding__card {
      padding: 1.35rem;
      border: 1px solid #334155;
      border-radius: .85rem;
      background: rgba(30, 41, 59, .65);
      text-align: center;
    }
    .account-onboarding__card h2 {
      margin: 0 0 .55rem;
      color: #f8fafc;
      font-size: 1.2rem;
    }
    .account-onboarding__card p {
      margin: 0;
      color: #cbd5e1;
      line-height: 1.55;
    }
    .account-onboarding__link {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: .5rem;
      margin-top: 1rem;
      padding: .7rem 1rem;
      border: 1px solid #0369a1;
      border-radius: .6rem;
      background: rgba(3, 105, 161, .18);
      color: #e0f2fe;
      font-weight: 600;
      text-decoration: none;
    }
    .account-onboarding__link:hover {
      border-color: #38bdf8;
      background: rgba(14, 165, 233, .28);
    }
    .account-onboarding__footer {
      padding: .5rem 2rem 1.5rem;
      text-align: center;
    }
    .account-onboarding__continue {
      width: 100%;
      padding: .75rem 1rem;
      border: 0;
      border-radius: .65rem;
      background: #0284c7;
      color: white;
      font: inherit;
      font-weight: 600;
      cursor: pointer;
    }
    .account-onboarding__continue:hover {
      background: #0ea5e9;
    }
    .account-onboarding__continue:disabled {
      cursor: wait;
      opacity: .65;
    }
    .account-onboarding__error {
      min-height: 1.25rem;
      margin: .55rem 0 0;
      color: #fca5a5;
      font-size: .8rem;
    }
    @media (max-width: 600px) {
      .account-onboarding__hero { padding: 1.5rem 1.25rem 1.1rem; }
      .account-onboarding__content { padding: .5rem 1.25rem 1rem; }
      .account-onboarding__footer { padding: .5rem 1.25rem 1.25rem; }
    }
  `;

  const overlay = document.createElement("div");
  overlay.className = "account-onboarding";
  overlay.setAttribute("role", "dialog");
  overlay.setAttribute("aria-modal", "true");
  overlay.setAttribute("aria-labelledby", "account-onboarding-title");

  const panel = document.createElement("section");
  panel.className = "account-onboarding__panel";

  const hero = document.createElement("div");
  hero.className = "account-onboarding__hero";

  const icon = document.createElement("div");
  icon.className = "account-onboarding__icon";
  icon.innerHTML = '<i class="fa-brands fa-github" aria-hidden="true"></i>';

  const title = document.createElement("h1");
  title.id = "account-onboarding-title";
  title.textContent = "Welcome to Overlord";

  const intro = document.createElement("p");
  intro.className = "account-onboarding__intro";
  intro.textContent = "Start with the project documentation to find setup instructions, usage guidance, and support information.";

  hero.append(icon, title, intro);

  const content = document.createElement("div");
  content.className = "account-onboarding__content";

  const card = document.createElement("div");
  card.className = "account-onboarding__card";

  const cardTitle = document.createElement("h2");
  cardTitle.textContent = "Project Documentation";

  const description = document.createElement("p");
  description.textContent = "The README contains the project's documentation and getting-started information.";

  const readmeLink = document.createElement("a");
  readmeLink.className = "account-onboarding__link";
  readmeLink.href = README_URL;
  readmeLink.target = "_blank";
  readmeLink.rel = "noopener noreferrer";
  readmeLink.innerHTML = '<i class="fa-brands fa-github" aria-hidden="true"></i> Open Project README';

  card.append(cardTitle, description, readmeLink);
  content.append(card);

  const footer = document.createElement("div");
  footer.className = "account-onboarding__footer";

  const continueButton = document.createElement("button");
  continueButton.className = "account-onboarding__continue";
  continueButton.type = "button";
  continueButton.textContent = "Continue";

  const error = document.createElement("p");
  error.className = "account-onboarding__error";
  error.setAttribute("role", "alert");

  footer.append(continueButton, error);
  panel.append(hero, content, footer);
  overlay.append(panel);

  document.head.append(style);
  document.body.append(overlay);
  document.body.style.overflow = "hidden";
  continueButton.focus();

  continueButton.addEventListener("click", async () => {
    continueButton.disabled = true;
    error.textContent = "";

    try {
      const response = await fetch("/api/auth/onboarding/complete", {
        method: "POST",
        credentials: "include",
        cache: "no-store"
      });

      if (!response.ok) {
        throw new Error("Could not save your onboarding status.");
      }

      overlay.remove();
      style.remove();
      document.body.style.overflow = previousBodyOverflow;
      onboardingVisible = false;
    } catch (err) {
      error.textContent = err instanceof Error
        ? err.message
        : "Please try again.";

      continueButton.disabled = false;
      continueButton.focus();
    }
  });
}