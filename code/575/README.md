## Wandering Robots

An alien ship named Eulertopia appears. A hologram called Katharina welcomes the investigating team. Over vast periods its cleaning robot Leonhard has contemplated life, the universe and everything, and claims to have found the answer. He will tell anyone who can locate him by solving the following problem.

Leonhard roams a $1000\times1000$ grid. Rooms are numbered from $1$, left to right across each successive row. Here is a smaller example.

![Room numbering](0575_wandering_robot_1_5x5.png)

His designers interpreted their instructions in two ways. With $d$ adjacent rooms accessible by a shared side, rule (i) gives staying and each of the $d$ moves the same probability $1/(d+1)$.

![Equal weight for all options](0575_wandering_robot_2_fixed.png)

Rule (ii) gives staying probability $1/2$ and divides the other half equally among the exits.

![Fixed stay probability](0575_wandering_robot_3_dynamic.png)

A single fair coin toss decided which rule to install, but its result was lost. After a very long time, the probability of finding him in a room numbered by a perfect square in a $5\times5$ grid is about $0.177976190476$. Find the corresponding probability for his $1000\times1000$ grid, rounded to twelve decimal places.

[Project Euler #575](https://projecteuler.net/problem=575)
