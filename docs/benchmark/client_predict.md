# Benchmarks of the prediction of the client

Conventions: [index](index.md). Code: `client/src/predict/`; run with `cd client && npm run bench` (`bench/predict.bench.ts`, Node, vitest bench). Behavior: [client](../client.md).

## Results

The map of Thanh Khe, a body of radius 24, a speed of 10; the mean time of `Predictor.presented`, which makes the character that is drawn in each frame.

| Case | Mean, µs |
|---|---|
| nothing predicted | 0.25 |
| a move of 5,000 units on its way (80 points) | 0.26 |

- The places of a move are worked out once, as far as the clock asks for them, and kept: a frame after the first is a lookup and an interpolation, so the cost does not grow with the length of the move. The first frame of a move pays for the ticks it reaches (about the cost of the walk that `walks` does in `pathfinding.ts`).
- A frame is 16 ms: the prediction takes about one part in 60,000 of it.

## What the start of a way is off by

The latency test (`npm run integration-latency` with `PREDICT=0` and without, 240 ways for each cell) measures how far the place that a way is worked out from is from the place the server began it from, in units (median / 90th / most):

| Round trip | No prediction | Prediction |
|---|---|---|
| 100 ms | 29.7 / 30.9 / 208.8 | 0 / 15.1 / 46.3 |
| 200 ms | 49.7 / 60.2 / 266.2 | 10 / 30 / 283.9 |
| 400 ms | 89.5 / 110.6 / 516.2 | 10.3 / 48.4 / 398 |
| 800 ms | 137.3 / 210.1 / 517.3 | 20.6 / 93.6 / 476.9 |

(the column of the points of the turns alone; the columns with a point every 64 and 32 units are alike.) The tick of this test is 5 ms, so a delay of the machine is worth ten times more ticks than in the game.
