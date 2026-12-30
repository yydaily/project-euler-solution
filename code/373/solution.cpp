#include <iostream>
#include <vector>
using namespace std;
using i64 = long long;

i64 visit(const vector<int>& primes, int n, int start, i64 d, i64 pairs, i64 single, i64 equal) {
    i64 total = 0;
    for (int i = start; i < int(primes.size()); ++i) {
        i64 p = primes[i], value = d * p;
        if (value > n) break;
        for (int e = 1; value <= n; ++e, value *= p) {
            // Local differences from exponent e-1 to e.
            i64 h = pairs * 6 * e, g = single * 2;
            i64 u = e % 2 ? 0 : equal * 2;
            i64 count = (2*h - 3*g + 3*u) / 6;
            i64 q = n / value;
            total += count * value * (q * (q + 1) / 2);
            if (q > p) total += visit(primes, n, i + 1, value, h, g, u);
        }
    }
    return total;
}

i64 solve(int n) {
    vector<bool> composite(n + 1);
    for (int p = 2; p*p <= n; ++p)
        if (!composite[p])
            for (int r = p*p; r <= n; r += p) composite[r] = true;

    vector<int> primes;
    for (int p = 5; p <= n; p += 4)
        if (!composite[p]) primes.push_back(p);
    return visit(primes, n, 0, 1, 1, 1, 1);
}

int main() {
    cout << solve(10000000) << '\n';
}
