#include <iostream>
#include <vector>
#include <algorithm>

const int ROOT = 3162277, CUT = 1800, SMALL = 20000;
std::vector<int> pi(ROOT+1), primes;
std::vector<signed char> mu(ROOT+1, 1);
std::vector<short> least(ROOT+1);
std::vector<std::vector<short>> table;
int size = 0;

void prepare() {
    if (size) return;
    for (int p = 2; p <= ROOT; ++p) {
        if (pi[p] != 0) {
            pi[p] = pi[p-1];
            continue;
        }
        pi[p] = pi[p-1] + 1;
        long long square = (long long)p*p;
        for (long long j = square; j <= ROOT; j += p) pi[(int)j] = -1;
        primes.push_back(p);
        for (int j = p; j <= ROOT; j += p) {
            mu[j] = -mu[j];
            if (least[j] == 0) least[j] = std::min(CUT, pi[p]);
        }
        for (long long j = square; j <= ROOT; j += square) mu[(int)j] = 0;
    }
    size = primes.size();
    table.assign(pi[CUT-1]+1, std::vector<short>(SMALL));
    for (int j = 0; j < SMALL; ++j) table[0][j] = j;
    for (int i = 1; i <= pi[CUT-1]; ++i)
        for (int j = 0; j < SMALL; ++j)
            table[i][j] = table[i-1][j] - table[i-1][j/primes[i-1]];
}

long long rough(long long x, int i) {
    if (i == 0) return x;
    if (x < SMALL) return table[i][(int)x];
    return rough(x, i-1) - rough(x/primes[i-1], i-1);
}

long long countValid(long long x, int i, int cap) {
    if (i > 0 && primes[i-1] >= CUT) {
        // At most two prime factors remain, possibly equal.
        long long total = 1 + std::max(0, pi[(int)x]-i);
        for (int j = i; j < size && (long long)primes[j]*primes[j] <= x; ++j)
            total += pi[(int)(x/primes[j])] - j;
        return total;
    }

    long long total = rough(x, i);
    for (int d = 2; (long long)d*d <= x; ++d)
        if (mu[d] != 0 && least[d] > i)
            total += mu[d]*rough(x/d/d, i);

    for (int j = i; j < size && (long long)primes[j]*primes[j] <= x; ++j) {
        int p = primes[j];
        long long remaining = x/p/p;
        for (int e = 2; remaining > 0 && e <= cap; ++e) {
            total += countValid(remaining, j+1, e);
            remaining /= p;
        }
    }
    return total;
}

long long solve() {
    prepare();
    return countValid(10000000000000L, 0, 43);
}

int main() {
    std::cout << solve() << '\n';
}
