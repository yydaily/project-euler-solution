#include <iostream>
#include <vector>
using namespace std;

int main() {
    constexpr int limit = 100;
    int maxK = 0;
    for (int t = limit; t >= 2; t /= 2)
        ++maxK;

    // Each group of k bases has the same set of exponents.
    vector<bool> seen(limit * maxK + 1);
    vector<int> counts(maxK + 1);
    for (int k = 1; k <= maxK; ++k) {
        counts[k] = counts[k - 1];
        for (int b = 2; b <= limit; ++b) {
            if (!seen[k * b]) {
                seen[k * b] = true;
                ++counts[k];
            }
        }
    }

    vector<bool> grouped(limit + 1);
    int total = 0;
    for (int base = 2; base <= limit; ++base) {
        if (grouped[base])
            continue;

        int k = 1;
        for (int a = base; a <= limit / base; ) {
            a *= base;
            grouped[a] = true;
            ++k;
        }
        total += counts[k];
    }
    cout << total << '\n';
    return 0;
}
