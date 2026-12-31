// Vue Router restores history before asynchronous results have a height.
// Only defer history navigation while a participating page is mounting.
let pending
export function deferScroll() {
  let resolve
  const ready = new Promise(done => { resolve = done })
  pending = ready
  return () => {
    if (pending === ready) pending = undefined
    resolve()
  }
}

export async function restoreScroll(position) {
  await pending
  return position
}
