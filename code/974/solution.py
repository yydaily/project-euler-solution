from functools import lru_cache


@lru_cache(None)
def count(left, mask, rem):
    if not left:
        return int(mask == 31 and rem == 0)
    return sum(count(left-1, mask ^ (1 << i), (10*rem+2*i+1) % 105)
               for i in range(5))


def solve(rank):
    length = 5
    while rank > count(length, 0, 0):
        rank -= count(length, 0, 0)
        length += 2
    answer = ""
    mask = rem = 0
    for left in reversed(range(length)):
        for i in range(5):
            digit = 2*i+1
            next_rem = (10*rem+digit) % 105
            size = count(left, mask ^ (1 << i), next_rem)
            if rank > size:
                rank -= size
            else:
                answer += str(digit)
                mask ^= 1 << i
                rem = next_rem
                break
    return answer


if __name__ == "__main__":
    print(solve(10000000000000000))
