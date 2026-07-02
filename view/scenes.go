package view

const SCENE_QUEUE = 0
const SCENE_SEARCH = 1

type SceneQueue struct {
	Scroll   int
	Position int
}

type SceneSearch struct {
	Scroll    int
	Position  int
	Directory string
}
