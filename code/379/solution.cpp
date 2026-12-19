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
    vector<int> mu(root+1, 1);
    vector<bool> composite(root+1);
    for (i64 p = 2; p <= root; ++p) {
        if (composite[p]) continue;
        for (i64 i = p; i <= root; i += p) {
            mu[i] = -mu[i];
            if (i > p) composite[i] = true;
        }
        for (i64 i = p*p; i <= root; i += p*p) mu[i] = 0;
    }
    i64 total = 0;
    for (i64 d = 1; d <= root; ++d)
        if (mu[d]) total += mu[d] * orderedTriples(n / (d*d));
    return (total + n) / 2;  // Each diagonal pair was counted just once.
}

int main() {
    cout << solve(1000000000000LL) << '\n';
}
