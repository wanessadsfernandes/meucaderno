// A Teoria avisa quando a aula de um card aparece na tela, e a Ficha desse card escuta: com a
// teoria consultada antes de responder, o card volta antes e a resposta não mexe no nível.
const ouvintes = new Set()

export function teoriaApareceu(cardId) {
  ouvintes.forEach((fn) => fn(cardId))
}

/** Devolve a função que para de escutar. */
export function aoVerTeoria(fn) {
  ouvintes.add(fn)
  return () => ouvintes.delete(fn)
}
