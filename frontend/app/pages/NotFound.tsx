import { isRouteErrorResponse, useRouteError } from "react-router";

export default function NotFound() {
  // TODO:
  // - Style the error components
  // - Handle other errors more gracefully
  const err = useRouteError();

  if (isRouteErrorResponse(err)) {
    if (err.status === 404 || err.statusText === "Not Found") {
      return (
        <div>
          <h1>Not Found</h1>
        </div>
      );
    }
  }

  return (
    <div>
      <h1>Whoops!</h1>
    </div>
  );
}
