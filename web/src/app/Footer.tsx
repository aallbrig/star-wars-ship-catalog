import { useListStarshipsQuery } from "../api/generated";
import { ReplicaFlagLink } from "../features/flags/ReplicaFlagLink";
import { useSearchParam } from "../features/starships/useSearchParam";

export function Footer() {
  const [shipId] = useSearchParam("ship");
  const fleet = useListStarshipsQuery({});
  const open = fleet.data?.items.find((s) => s.id === shipId);

  return (
    <footer className="site-footer border-top mt-5 py-4">
      <div className="container d-flex flex-wrap gap-3 justify-content-between align-items-center small">
        <span className="text-body-secondary">
          Data: <a href="https://swapi.tech">swapi.tech</a> · Pictures:{" "}
          <a href="https://starwars.fandom.com">Wookieepedia</a> · A non-commercial fan project
        </span>
        <ReplicaFlagLink starship={open} />
      </div>
    </footer>
  );
}
