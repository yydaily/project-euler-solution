#include <iostream>
#include <vector>
#include <iomanip>
#include <cmath>

const long long MOD = 1000000000;

long long initial(long long x) {
    long long a = x, b = x+1;
    if (a%2 == 0) a /= 2;
    else b /= 2;
    long long triangle = (a%MOD)*(b%MOD)%MOD;
    return (triangle*triangle + MOD-1)%MOD;
}

long long solve(long long limit) {
    int root = (int)std::sqrt(limit);
    std::vector<int> low(root+1), high(root+1);
    for (int i = 1; i <= root; ++i) {
        low[i] = initial(i);
        high[i] = initial(limit/i);
    }

    // A high denominator can contain at most one already processed prime.
    std::vector<int> active;
    std::vector<bool> used(root+1);
    for (int i = 2; i <= root; i++) active.push_back(i);
    for (int p = 2; p <= root; ++p) {
        long long before = low[p-1];
        if (low[p] == before) continue;
        long long square = (long long)p*p, cube = square*p%MOD;
        int keep = 0;
        long long end = limit/square;
        for (int i : active) {
            if (i > end) break;
            if (i%p == 0) {
                if (used[i] || (i/p)%p == 0) continue;
                used[i] = true;
            }
            active[keep++] = i;
            long long j = (long long)i*p;
            long long value = j <= root ? high[(int)j] : low[(int)(limit/j)];
            high[i] = (high[i] + MOD - cube*(value-before)%MOD)%MOD;
        }
        active.resize(keep);
        for (int x = root; x >= square; --x)
            low[x] = (low[x] + MOD - cube*(low[x/p]-before)%MOD)%MOD;
    }

    long long total = 0;
    for (int p = 2; p <= root; ++p)
        if (low[p] != low[p-1])
            total = (total + ((long long)p*p*p%MOD)*(high[p]-low[p]))%MOD;
    return (total + MOD)%MOD;
}

int main() {
    std::cout << std::setw(9) << std::setfill('0') << solve(1000000000000LL) << '\n';
}
