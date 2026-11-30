# Benchmarks of the prediction of the client

Conventions: [index](index.md). Code: `client/src/predict/`; run with `cd client && npm run bench` (`bench/predict.bench.ts`, Node, vitest bench). Behavior: [client](../client.md).

## Results

The village of Ben Lieu, a body of radius 24, a speed of 10 units a tick; the mean time of one frame of the prediction (`Predictor.update`, which takes what the server told and makes the character that is drawn with the Smoother, and `presented`).

| Case | Mean, µs |
|---|---|
| nothing predicted | 0.50 |
| a move of 5,000 units on its way (80 points) | 0.70 |

- The places of a move are worked out once, as far as the clock asks for them, and kept: a frame after the first is a lookup, an interpolation and a step of the Smoother, so the cost does not grow with the length of the move. The first frame of a move pays for the ticks it reaches (about the cost of the walk that `walkThrough` does in `pathfinding.ts`).
- A frame is 16 ms: the prediction takes about one part in 20,000 of it.

## What the start of a way is off by

The latency test (`npm run integration-latency` with `PREDICT=0` and without, 240 ways for each cell) measures how far the place that a way is worked out from is from the place the server began it from, in units (median / 90th / most):

These numbers were taken on the map of Thanh Khe that the world had before the village of Ben Lieu, and the test has not been run again on the new one (it takes about 25 minutes).

| Round trip | No prediction | Prediction |
|---|---|---|
| 100 ms | 29.7 / 30.9 / 208.8 | 0 / 15.1 / 46.3 |
| 200 ms | 49.7 / 60.2 / 266.2 | 10 / 30 / 283.9 |
| 400 ms | 89.5 / 110.6 / 516.2 | 10.3 / 48.4 / 398 |
| 800 ms | 137.3 / 210.1 / 517.3 | 20.6 / 93.6 / 476.9 |

(the column of the points of the turns alone; the columns with a point every 64 and 32 units are alike.) The tick of this test is 5 ms, so a delay of the machine is worth ten times more ticks than in the game.

The Smoother and the average of how late the server took the last commands (the bias) were measured the same way (1,200 scenarios, 240 for each cell), on the column of the points of the turns alone:

| Round trip | Prediction, before the Smoother | Smoother, no bias | Smoother and bias |
|---|---|---|---|
| 100 ms | 0 / 15.1 / 46.3 | 8 / 20 / 46.3 | 9.1 / 19.7 / 442 |
| 400 ms | 10.3 / 48.4 / 398 | 11.4 / 46.3 / 421.8 | 16 / 50 / 482.8 |
| 800 ms | 20.6 / 93.6 / 476.9 | 29.5 / 135.1 / 507.9 | 29.7 / 120.6 / 506.4 |

- The Smoother does not change where a way begins (that is worked out from the prediction, and not from what is drawn), so the differences between the first two columns are the variation of the test: its one-way delay varies by half, and each cell has 240 ways.
- The bias made no difference that this test can show: the middle of the start is the same, and the most is no better. The differences between the commands and the clock vary from one command to the next and are not a steady offset, so there is nothing for an average to learn. It stays as a setting (`biasKept`, 8 by default; 0 leaves it out).
