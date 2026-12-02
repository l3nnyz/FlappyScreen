# FlappyScreen

Un Flappy Bird directement sur le bureau Windows, sans fenêtre visible.

![Démo sur le bureau Windows](docs/demo.gif)

## Fonctionnalités

- Le jeu s'affiche par-dessus le bureau : seuls l'oiseau, les tuyaux et le score sont visibles.
- Les clics traversent le jeu : on peut continuer à utiliser ses applications pendant une partie.
- Les touches Espace et Échap ne déclenchent rien dans les autres applications pendant que le jeu tourne.
- Écran titre, compteur de score et meilleur score de la session.

## Commandes

- Touche **Espace** : démarrer, sauter, rejouer
- Touche **Échap** : quitter

## Affichage sur le bureau

Le jeu est une fenêtre sans bordure, au fond transparent et toujours au premier plan.
Elle fait un pixel de moins que l'écran en hauteur : sinon Windows la considère comme une application plein écran
et le fond transparent devient noir.

L'affichage est géré par [Ebitengine](https://ebitengine.org/), un moteur de jeu 2D pour Go, qui dessine les images avec OpenGL.
Le fond transparent n'est pas possible avec DirectX, qui est utilisé par défaut sur Windows : Ebitengine passe donc automatiquement en OpenGL.

## TODO

- [ ] Sauvegarder le score dans un fichier
- [ ] Sons (saut, point, collision)
- [ ] Choix de la couleur des tuyaux

## Compilation

Prérequis : Windows 10 ou 11 et Go 1.27 ou plus récent.

```
go run .
```

Ou lancer `build.bat`, qui produit `FlappyScreen.exe`.
