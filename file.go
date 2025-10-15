package main

import (
    . "mon_projet_traceur/peterlib"
)

func Carre(nbPas int) {
	Down()
    Color("blue")
    for i := 0; i < 4; i++ {
        Forward(nbPas)
        Right()
    }
}

func Triangle(nbPas int) {
    Up()
    Forward(nbPas)
    Right()
    Forward(3)
    Left()
    Forward(0)
    Pivote(-90)
    Down()

    Color("red")
    for i := 0; i < 3; i++ {
        Forward(nbPas)
        Pivote(120)
    }

    Up()
}

func main() {
	  const taille = 3
	  const n =3
	  const z =3
    Carre(taille)
    Triangle(taille)
	Up()
	Left()
	Forward(n)
	Left()
	Backward(z)
    Up()
    Right()
    Forward(n)
    Right()
    Forward(n)
    Forward(n)
    Right()
    Forward(n)
    Down()
    Carre(taille)
    Triangle(taille)
	Up()
	Left()
	Forward(n)
	Left()
    Up()
    Right()
    Forward(n)
    Right()
    Forward(n)
    Forward(n)
    Forward(n)
    Right()
    Forward(n)
    Down()
    Carre(taille)
    Triangle(taille)
	Up()
	Left()
	Forward(n)
	Left()
    Play()
}