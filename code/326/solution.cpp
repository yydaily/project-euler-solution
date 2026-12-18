#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

i64 solve(i64 n, int m) {
    i64 full = n / (6 * m);
    int tail = (int) (n % (6 * m));
    vector<i64> counts(m);
    counts[0] = 1;
    int prefix = 0;
    for (int k = 0; k < m && (full > 0 || 6 * k < tail); ++k) {
        int block[] = {4*k + 1, 3*k + 1, k, 6*k + 3, k, 3*k + 3};
        for (int j = 0; j < 6; ++j) {
            prefix = (prefix + block[j]) % m;
            counts[prefix] += full + (6 * k + j < tail ? 1 : 0);
        }
    }
    i64 total = 0;
    for (i64 c : counts) total += c * (c - 1) / 2;
    return total;
}

int main() {
    cout << solve(1000000000000LL, 1000000) << '\n';
}
