import { StarshipsPage } from "./features/starships/StarshipsPage";

export function App() {
  return (
    <>
      <nav className="navbar bg-dark" data-bs-theme="dark">
        <div className="container">
          <span className="navbar-brand mb-0 h1">Starship Catalog</span>
        </div>
      </nav>
      <main className="container py-4">
        <StarshipsPage />
      </main>
    </>
  );
}
