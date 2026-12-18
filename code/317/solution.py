from math import pi


def volume(height, speed, gravity):
    scale = speed * speed / gravity
    peak = height + scale / 2
    return pi * scale * peak * peak


if __name__ == "__main__":
    print(f"{volume(100, 20, 9.81):.4f}")
