def solve():
    words = "affine plane radically integral local field open oriented line section jacobian orthogonal kernel embedding"
    return "".join(word[0] for word in words.split())


if __name__ == "__main__":
    print(solve())
