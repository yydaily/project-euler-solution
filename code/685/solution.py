from math import comb, isqrt

MOD = 10**9+7


def ways(length, deficit):
    if length == 0:
        return int(deficit == 0)
    deficit = min(deficit, 9*length-deficit)
    return sum((-1)**i*comb(length, i)*comb(length+deficit-10*i-1, deficit-10*i)
               for i in range(deficit//10+1))


def select(target, rank):
    length = (target+8)//9
    h = 9*length-target
    while ways(length, h) < rank:
        length += 1
        h += 9
    ans = pow(10, length, MOD)-1
    while h:
        if h == 1:
            ans -= pow(10, length-rank, MOD)
            break
        if h == 2:
            # Count from the end to locate the group of the first non-nine.
            after = length*(length+1)//2-rank
            size = (isqrt(8*after+1)+1)//2
            index = size*(size+1)//2-after
            ans -= pow(10, size-1, MOD) + pow(10, size-index, MOD)
            break
        total = ways(length, h)
        if total-ways(length-1, h) < rank:
            lo, hi = 1, length
            while lo+1 < hi:
                mid = (lo+hi)//2
                if total-ways(length-mid, h) < rank:
                    lo = mid
                else:
                    hi = mid
            length -= lo
            rank -= total-ways(length, h)
        length -= 1
        for d in range(min(9, h), 0, -1):
            count = ways(length, h-d)
            if rank <= count:
                ans -= d*pow(10, length, MOD)
                h -= d
                break
            rank -= count
    return ans % MOD


def solve(n):
    return sum(select(i**3, i**4) for i in range(1, n+1)) % MOD


if __name__ == "__main__":
    print(solve(10000))
