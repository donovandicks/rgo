export async function createInsight(statement: string): Promise<boolean> {
  const response = await fetch("/api/insights/", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ statement }),
  });
  return response.ok;
}

