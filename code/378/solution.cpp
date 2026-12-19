#include <iostream>
#include <iomanip>
#include <vector>
using namespace std;
using i64 = long long;
constexpr i64 MOD = 1000000000000000000LL;

i64 solve(int n) {
    // odd[j] counts the divisors of 2*j+1, in complementary pairs.
    vector<unsigned short> odd((n+2)/2, 2);
    odd[0] = 1;
    for (int d = 3; d*d <= n+1; d += 2) {
        for (int j = d*d/2; j < (int)odd.size(); j += d) odd[j] += 2;
        --odd[d*d/2];
    }

    // Suffix Fenwick trees for singles and decreasing pairs.
    constexpr int size = 1 << 16;
    vector<i64> singles(size), pairs(size);
    i64 total = 0;
    for (int i = 1; i <= n; ++i) {
        int k = (i+1)/2, e = __builtin_ctz(k);
        int count = (e+1) * odd[k >> (e+1)] * odd[i/2];
        i64 larger = 0, triples = 0;
        for (int j = count+1; j < size; j += j & -j) {
            larger += singles[j];
            triples += pairs[j];
        }
        for (int j = count; j > 0; j -= j & -j) {
            ++singles[j];
            pairs[j] += larger;
        }
        total += triples;
        if (total >= MOD) total -= MOD;
    }
    return total;
}

int main() {
    cout << setfill('0') << setw(18) << solve(60000000) << '\n';
}
