#include <iostream>
#include <vector>

using namespace std;
using i64 = long long;

i64 solve(int k) {
    int r = 1;
    for (int i = 0; i < k; ++i) r *= 5;
    // Each odd sum of two squares is 1 mod 4. Enumerate odd x and even y.
    vector<short> reps(r / 2 + 1);
    for (int x = 1; x * x <= 2 * r; x += 2) {
        ++reps[x * x / 4];
        for (int y = 2; x * x + y * y <= 2 * r; y += 2)
            reps[(x * x + y * y) / 4] += 2;
    }
    auto count = [&](int t) {
        // Removing factors of 2 preserves the number of representations.
        while ((t & 1) == 0) t >>= 1;
        return t % 4 == 1 ? reps[t / 4] : 0;
    };

    i64 total = r;
    for (int z = 1; z < r; ++z) {
        int ways = count(r - z) * count(r + z);
        if (ways == 0) continue;
        // The only shared odd prime is 5, with equal exponents.
        int e = 0;
        for (int t = z; t % 5 == 0; t /= 5) ++e;
        ways = ways / ((e + 1) * (e + 1)) * (2 * e + 1);
        total += 4LL * z * ways;
    }
    return 6 * (1LL << k) * total;
}

int main() {
    cout << solve(10) << '\n';
}
