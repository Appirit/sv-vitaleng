// Colle minimale entre HTMX et la sous-fenêtre <dialog id="modal">.
// Aucune règle métier ici : tout est décidé par le serveur.

const modal = () => document.getElementById("modal");

// Réponse non vide -> ouvre la sous-fenêtre ; réponse vide -> la ferme
document.body.addEventListener("htmx:afterSwap", (e) => {
  const d = modal();
  if (e.detail.target !== d) return;
  if (d.innerHTML.trim() === "") {
    if (d.open) d.close();
  } else if (!d.open) {
    d.showModal();
  }
  const f = d.querySelector("[autofocus]");
  if (f) f.focus();
});

// Fermeture (bouton, Échap) : on vide le contenu
document.addEventListener("DOMContentLoaded", () => {
  modal().addEventListener("close", () => { modal().innerHTML = ""; });
});

function fermerModal() {
  modal().close();
}

function ajouterActe() {
  htmx.ajax("GET", "/ui/actes/nouveau", { target: "#modal", swap: "innerHTML" });
}

// Raccourci clavier : Inser = nouvel acte
document.addEventListener("keydown", (e) => {
  if (e.key === "Insert" && !modal().open) {
    e.preventDefault();
    ajouterActe();
  }
});

// Erreur serveur : on l'affiche plutôt que de l'ignorer
document.body.addEventListener("htmx:responseError", (e) => {
  alert("Erreur " + e.detail.xhr.status + " : " + e.detail.xhr.responseText);
});
