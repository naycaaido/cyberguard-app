export function reportPayload(form, includeStatus) {
  const { reported_url, title, description, category_id, status } = form
  return { reported_url, title, description, category_id: Number(category_id), ...(includeStatus ? { status } : {}) }
}
