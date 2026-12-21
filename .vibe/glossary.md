# Ubiquitous Language

## Screenpack
The look of the game around the fights: a folder holding a root file `screenpack.json` (identity, fonts, text styles, default sounds and music) and optional screen files under `screens/`. It describes appearance only, never behavior.
**Do not confuse with:** lifebars, which are not part of a screenpack.
_Sources: `model.go`, `load.go`_

## Default screenpack
The screenpack that has every screen, built into the program. A screen or a part another screenpack leaves out is taken from it, and keeps using its text styles, fonts and assets.
_Sources: `default_fs.go`, `resolve.go`_

## Screen
One of the twelve screens around the fights (title, character select, stage select, match setup, versus, options, pause, move list, results, continue, victory, error), each described by its own file. Every screen has a background, a foreground, music, sounds, text styles and a transition, plus its own parts.
_Sources: `model.go`, `schema/schema.go`_

## Part
A named piece of a screen that shows something the game supplies, such as the title's logo and menu or the character select's grid. A part a screen leaves out is the default screen's part; the screen's other fields are never merged.
**Do not confuse with:** element, which the screenpack fully describes itself.
_Sources: `model.go`, `resolve.go`_

## Fallback
Filling a screenpack's missing screens and parts from the default screenpack. Each filled item is recorded as coming from the default, so the game draws it with the default's resources.
_Sources: `resolve.go`_

## Source
Which screenpack a screen or a part comes from: the pack itself or the default screenpack.
_Sources: `resolve.go`_

## Element
One drawn thing on a screen: an image (still, or a sprite-sheet frame or animation), a text, or a rectangle, placed by a layout and optionally given a transition.
_Sources: `model.go`, `load.go`_

## Layout
How an element or a part is placed: its pivot point is set on an anchor point of the screen, then moved by an offset in hundredths of the screen height. A size with one side left out keeps the image's aspect ratio.
_Sources: `model.go`_

## Text style
How a text is drawn: font, size, color, alignment, outline, shadow, uppercase. A screen's own text styles are looked up before the root file's.
_Sources: `model.go`, `load.go`_

## Sprite sheet
An image cut into named frames, with named animations that play those frames in order, each for a number of milliseconds. Elements and button icons refer to its frames and animations.
_Sources: `model.go`, `load.go`_

## Menu
The arrangement and styling of the entries the game offers on a screen. A screenpack can order and hide entries and style them as normal, active, disabled or flagged, but never add one.
_Sources: `model.go`_

## Team menu
Each side's menu on the character select for choosing a team mode (single, simul, turns, tag) and the fighter count. It cannot hide every team mode.
_Sources: `model.go`, `load.go`_

## Team portraits
The places of a side's team members' portraits on the character select and versus screens, leader first.
_Sources: `model.go`_

## Demo
The title's attract mode: after the title sits idle for a while, a demo fight plays for a set time, with or without the lifebar.
_Sources: `model.go`_

## Transition
How a screen or an element enters and leaves: an in effect and an out effect, each with a kind, a duration, a delay, an easing and a starting value.
_Sources: `model.go`_

## Warning color
The tint the game gives to what it flags as a problem, such as two actions on one key, when a menu has no flagged style.
_Sources: `model.go`_

## Problem
One thing wrong in a screenpack: the file, the location of the faulty value and the reason. Loading reports every problem at once and fails if there is any.
**Do not confuse with:** warning, which does not stop loading.
_Sources: `load.go`, `schema/schema.go`_

## Warning
A problem that does not stop loading, such as an unknown file under `screens/`, which is ignored.
_Sources: `load.go`, `model.go`_

## Silent screen
A screen whose file asks for no music (`"music": null`), as opposed to leaving music out, which keeps the music already playing or uses the root music.
_Sources: `load.go`, `model.go`_
