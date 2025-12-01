export async function deleteInsight(id: string): Promise<boolean> {
  const response = await fetch(`/api/insights/${id}`, { method: "DELETE" });
  return response.ok;
}
