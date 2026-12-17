#include <algorithm>
#include <iostream>
#include <numeric>
#include <vector>

int main() {
    constexpr int limit = 120000;
    std::vector<int> rad(limit, 1);
    for (int p = 2; p < limit; ++p) {
        if (rad[p] == 1)
            for (int n = p; n < limit; n += p)
                rad[n] *= p;
    }

    std::vector<int> candidates(limit / 2 - 1);
    std::iota(candidates.begin(), candidates.end(), 1);
    std::sort(candidates.begin(), candidates.end(),
              [&](int a, int b) { return rad[a] < rad[b]; });
    long long total = 0;
    for (int c = 3; c < limit; ++c) {
        int bound = c / rad[c];
        for (int a : candidates) {
            // b > a >= 1, so rad(b) is at least 2.
            if (2 * rad[a] >= bound)
                break;
            if (2 * a < c && 1LL * rad[a] * rad[c - a] < bound && std::gcd(a, c) == 1)
                total += c;
        }
    }
    std::cout << total << '\n';
}
