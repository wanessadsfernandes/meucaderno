export function getUsuarioId() {
    let usuarioId = localStorage.getItem('usuario_id');
    if (!usuarioId) {
      usuarioId = crypto.randomUUID();
      localStorage.setItem('usuario_id', usuarioId);
    }
    return usuarioId;
}