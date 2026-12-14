import { useGetCurrentUserQuery } from "../../api/generated";

export function UserMenu() {
  const { data } = useGetCurrentUserQuery();
  if (data === undefined) {
    return null;
  }
  return (
    <div className="d-flex align-items-center gap-2 text-light small">
      <span className="d-none d-sm-inline" title={data.email}>
        {data.name}
      </span>
      <button
        type="button"
        className="btn btn-outline-light btn-sm"
        onClick={() => {
          window.location.assign("/oauth2/sign_out?rd=%2F");
        }}
      >
        Sign out
      </button>
    </div>
  );
}
