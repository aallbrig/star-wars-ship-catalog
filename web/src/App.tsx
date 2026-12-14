import { Footer } from "./app/Footer";
import { StarshipsPage } from "./features/starships/StarshipsPage";
import { UserMenu } from "./features/session/UserMenu";

export function App() {
  return (
    <>
      <nav className="navbar bg-dark position-relative" data-bs-theme="dark">
        <div className="container">
          <span className="navbar-brand mb-0 h1">Starship Catalog</span>
          <UserMenu />
        </div>
      </nav>
      <main className="container py-4">
        <StarshipsPage />
      </main>
      <Footer />
    </>
  );
}
