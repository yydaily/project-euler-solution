#include <iostream>
#include <vector>
#include <algorithm>

const int ROOT = 3162277, LIMIT = 10000000, SMALL = 50000;
std::vector<int> pi(LIMIT+1), mu(ROOT+1, 1), least(ROOT+1), primes(ROOT+1);
std::vector<std::vector<int>> table;
int size = 0;

void prepare() {

    for (int p = 2; p <= LIMIT; ++p) {
        if (pi[p] != 0) {
            pi[p] = pi[p-1];
            continue;
        }
        pi[p] = pi[p-1] + 1;
        long long square = (long long)p*p;
        for (long long j = square; j <= LIMIT; j += p) pi[(int)j] = -1;
        if (p > ROOT) continue;
        primes[size++] = p;
        for (int j = p; j <= ROOT; j += p) {
            mu[j] = -mu[j];
            if (least[j] == 0) least[j] = size;
        }
        for (long long j = square; j <= ROOT; j += square) mu[(int)j] = 0;
    }
    table.assign(pi[999]+1, std::vector<int>(SMALL));
    for (int j = 0; j < SMALL; ++j) table[0][j] = j;
    for (int i = 1; i <= pi[999]; ++i)
        for (int j = 0; j < SMALL; ++j)
            table[i][j] = table[i-1][j] - table[i-1][j/primes[i-1]];
}

long long rough(long long x, int i) {
    if (i == 0) return x;
    if (x < SMALL) return table[i][(int)x];
    return rough(x, i-1) - rough(x/primes[i-1], i-1);
}

long long countValid(long long x, int i, int cap) {
    if (i > 0 && primes[i-1] >= 1000) {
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
