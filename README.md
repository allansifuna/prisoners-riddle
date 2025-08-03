# Prisoners and Boxes Simulation (Inspired by Veritasium's Video)

This project is a Go simulation of the famous "100 prisoners problem", popularized by [Veritasium](https://www.youtube.com/watch?v=iSNsgj1OCLA) on YouTube. The problem explores probability, strategy, and how collaboration can dramatically increase the odds of success in an otherwise hopeless scenario.

## The Problem

100 prisoners are each assigned a unique number from 1 to 100. There are also 100 boxes, each containing a random prisoner's number. Each prisoner is allowed to open **up to 50 boxes**, one at a time, in search of their own number.

- If **every prisoner** finds their number within their 50 attempts, they are **all set free**.
- If **even one** prisoner fails, they are all **executed**.

The prisoners are not allowed to communicate once the process starts, but they may agree on a strategy beforehand.

## Strategies Implemented

### 1. Random Strategy (`RandomStrategy`)
Each prisoner opens 50 boxes at random. This strategy has a very low probability of success — practically 0%.

### 2. Clever Strategy (`CleverStrategy`)
Each prisoner starts by opening the box with their own number on it. If the number inside is their own, they succeed. If not, they continue by opening the box whose number matches the one they just found, repeating this process up to 50 times.

This approach leverages **cycle-following** in the permutation and **dramatically increases** the chances of success to over **31%**.

## How It Works

- `SetupPrisoners`: Initializes the prisoners.
- `SetupBoxes`: Randomly shuffles prisoner numbers into boxes.
- `CleverStrategy`: Each prisoner follows a deterministic path (cycle) to find their number, starting from their own index.
- The simulation checks whether all prisoners succeeded with the chosen strategy.

## Usage

```bash
go run main.go
