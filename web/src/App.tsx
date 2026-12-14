import { Footer } from "./app/Footer";
import { useShipId } from "./app/url";
import { ShipPage } from "./features/starships/ShipPage";
import { StarshipsPage } from "./features/starships/StarshipsPage";
import { UserMenu } from "./features/session/UserMenu";

export function App() {
  const shipId = useShipId();
  return (
    <>
      <nav className="navbar bg-dark position-relative" data-bs-theme="dark">
        <div className="container">
          <span className="navbar-brand mb-0 h1">Starship Catalog</span>
          <UserMenu />
        </div>
      </nav>
      <main className="container py-4">
        {shipId === "" ? <StarshipsPage /> : <ShipPage id={shipId} />}
      </main>
      <Footer />
    </>
  );
}
