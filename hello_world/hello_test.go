package main

import "testing"

func TestHello(t *testing.T) {
	t.Run("saying hellow to people", func(t *testing.T) {
		got := Hello("Gabo", "")
		want := "Hello, Gabo"

		assertCorrectMessage(t, got, want)
	})
	t.Run("say 'Hello, World' when an empty string is supplied", func(t *testing.T) {
		got := Hello("", "")
		want := "Hello, World"

		assertCorrectMessage(t, got, want)

	})

	t.Run("in spanish", func(t *testing.T) {
		got := Hello("Eloddie", "Spanish")
		want := "Hola, Eloddie"

		assertCorrectMessage(t, got, want)
	})

	t.Run("in french", func(t *testing.T) {
		got := Hello("Eloddie", "French")
		want := "Bonjour, Eloddie"

		assertCorrectMessage(t, got, want)
	})

}

func assertCorrectMessage(t testing.TB, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
