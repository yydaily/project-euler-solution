from math import acos, cos, pi


def solve(steps):
    tolerance = pi/(6*2**(steps-1))
    a = int(1/(2*cos(pi/3-tolerance)-1)) + 1
    delta = pi/3 - acos((a+1)/(2*a))
    assert delta < tolerance <= 4*delta
    return 3*a+1


if __name__ == "__main__":
    print(solve(20))
