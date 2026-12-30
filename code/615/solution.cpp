#include <iostream>
#include <vector>
#include <algorithm>

const long long MOD = 123454321;
std::vector<int> primes;
int count;

void visit(long long x, int start, long long limit) {
    if (x%2 != 0) return;
    long long half = x/2, twice = 2*limit/half;
    auto end = std::upper_bound(primes.begin()+start, primes.end(), twice/2);
    int stop = (int)(end-primes.begin());
    count += stop-start;  // All children, including leaves.
    if (half%2 != 0) return;
    for (int j = start; j < stop; ++j) {
        long long p = primes[j];
        if (p*p > twice) break;
        visit(half*p, j, limit);
    }
}

int countUpTo(long long unit, long long limit) {
    count = 0;
    for (long long x = unit; x <= limit; x *= 2) {
        ++count;
        visit(x, 0, limit);
    }
    return count;
}

long long solve(int factors, int rank) {
    primes.clear();
    std::vector<bool> composite(2*rank+1);
    for (int p = 3; p <= 2*rank; p += 2) {
        if (composite[p]) continue;
        primes.push_back(p);
        if (p <= 2*rank/p)
            for (int i = p*p; i <= 2*rank; i += p+p) composite[i] = true;
    }
    // At most 34 odd factors when rank <= 10^6.
    int shift = factors < 34 ? factors : 34;
    long long unit = 1LL << shift;
    long long lo = unit-1, hi = unit;
    while (countUpTo(unit, hi) < rank) {
        lo = hi;
        hi = std::min(2*hi, rank*unit);
    }
    while (hi-lo > 1) {
        long long mid = (lo+hi)/2;
        if (countUpTo(unit, mid) >= rank) hi = mid;
        else lo = mid;
    }
    long long answer = hi%MOD, base = 2;
    for (int e = factors-shift; e > 0; e /= 2) {
        if (e%2 == 1) answer = answer*base % MOD;
        base = base*base % MOD;
    }
    return answer;
}

int main() {
    std::cout << solve(1000000, 1000000) << '\n';
}
