#include <cmath>
#include <iostream>
#include <vector>
using namespace std;
using i64 = long long;

i64 orderedTriples(i64 x) {
    i64 total = 0;
    for (i64 a = 1; a*a*a <= x; ++a) {
        i64 y = x / a, m = sqrt(y);
        // Sort a <= b <= c. Correct multiplicities for a=b and b=c.
        i64 count = 0;
        for (i64 b = a; b <= m; ++b) count += y/b - b + 1;
        total += 6*count - 3*(y/a-a+1) - 3*(m-a+1) + 1;
    }
    return total;
}

i64 solve(i64 n) {
    int root = sqrt(n);
    // Sentinel 2 means not visited. Only primes up to sqrt(root) are needed.
    vector<signed char> mu(root + 1, 2);
    vector<int> primes;
    if (root > 0) mu[1] = 1;
    for (int i = 2; i <= root; ++i) {
        if (mu[i] == 2) {
            mu[i] = -1;
            if (i <= root / i) primes.push_back(i);
        }
        for (int p : primes) {
            if (p > root / i) break;
            if (i % p == 0) {
                mu[i * p] = 0;
                break;
            }
            mu[i * p] = -mu[i];
        }
    }
    i64 total = 0;
    for (i64 d = 1; d <= root; ++d)
        if (mu[d]) total += mu[d] * orderedTriples(n / (d*d));
    return (total + n) / 2;  // Each diagonal pair was counted just once.
}

int main() {
    cout << solve(1000000000000LL) << '\n';
}
