package main

import (
	"fmt"
	"strconv"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func main() {
	app := tview.NewApplication()

	var (
		inputA  = tview.NewInputField().SetLabel("A: ")
		inputB  = tview.NewInputField().SetLabel("B: ")
		opDrop  = tview.NewDropDown().SetLabel("Op: ")
		result  = tview.NewTextView().SetTextAlign(tview.AlignLeft)
		help    = tview.NewTextView().SetText("Tab/Shift+Tab: move | Enter (in A/B): compute | q/Ctrl+C: quit")
		form    = tview.NewForm()
		ops     = []string{"+", "-", "*", "/", "sqrt"}
		opIndex = 0
	)

	opDrop.SetOptions(ops, func(_ string, index int) {
		opIndex = index
	})
	opDrop.SetCurrentOption(0)

	compute := func() {
		aStr := inputA.GetText()
		bStr := inputB.GetText()

		a, err := strconv.Atoi(aStr)
		if err != nil {
			result.SetText(fmt.Sprintf("Error: A must be an integer (got %q)", aStr))
			return
		}
		op := ops[opIndex]

		b := 0
		if op != "sqrt" {
			b, err = strconv.Atoi(bStr)
			if err != nil {
				result.SetText(fmt.Sprintf("Error: B must be an integer (got %q)", bStr))
				return
			}
		}

		v, err := evalInt(a, op, b)
		if err != nil {
			result.SetText("Error: " + err.Error())
			return
		}
		result.SetText(fmt.Sprintf("Result: %d", v))
	}

	// Compute on Enter when the user is done typing A or B.
	inputA.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			compute()
		}
	})
	inputB.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			compute()
		}
	})

	form.
		AddFormItem(inputA).
		AddFormItem(opDrop).
		AddFormItem(inputB).
		AddButton("Compute", compute).
		AddButton("Clear", func() {
			inputA.SetText("")
			inputB.SetText("")
			opDrop.SetCurrentOption(0)
			result.SetText("")
			app.SetFocus(inputA)
		}).
		AddButton("Quit", func() { app.Stop() })

	form.SetBorder(true).SetTitle("TUI Calculator").SetTitleAlign(tview.AlignLeft)

	layout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(form, 0, 1, true).
		AddItem(result.SetBorder(true).SetTitle("Output"), 3, 0, false).
		AddItem(help, 1, 0, false)

	app.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		switch {
		case ev.Rune() == 'q' || ev.Rune() == 'Q':
			app.Stop()
			return nil
		case ev.Key() == tcell.KeyCtrlC:
			app.Stop()
			return nil
		}
		return ev
	})

	if err := app.SetRoot(layout, true).EnableMouse(false).Run(); err != nil {
		panic(err)
	}
}
