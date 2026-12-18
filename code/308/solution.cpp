#include <iostream>
#include <vector>
#include <algorithm>
#include <stdexcept>

using namespace std;
using i64 = long long;

i64 iterations(int target) {
    int limit = 128;
    vector<int> spf;
    while (true) {
        spf.resize(limit + 1);
        for (int i = 2; i <= limit; ++i)
            spf[i] = i;
        int primes = 0;
        for (int p = 2; p <= limit; ++p) {
            if (spf[p] != p)
                continue;
            ++primes;
            if (p <= limit / p)
                for (int j = p * p; j <= limit; j += p)
                    if (spf[j] == j)
                        spf[j] = p;
        }
        if (primes >= target)
            break;
        limit *= 2;
    }

    i64 total = 0;
    for (int n = 2; n <= limit; ++n) {
        int last = n / spf[n];
        // Setup, failed divisors, successful divisor, leftover factors of 7.
        total += 3 * n - 1 + (n - 1 - last) * (6LL * n + 2) + 4 * n + 2 + last - 1;
        // Group equal values of floor(n/d) for the remaining cost.
        int d = last;
        while (d < n) {
            int q = n / d, end = min(n - 1, n / q);
            total += 2LL * q * (end - d + 1);
            d = end + 1;
        }
        if (last == 1 && --target == 0)
            return total;
    }
    throw logic_error("Insufficient primes");
}

int main() {
    cout << iterations(10001) << '\n';
}
