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

    std::vector<int> candidates;
    for (int x = 1; x < limit; ++x)
        if (2LL * rad[x] * (rad[x] + 1) < limit)
            candidates.push_back(x);
    std::sort(candidates.begin(), candidates.end(),
              [&](int x, int y) { return rad[x] < rad[y]; });
    long long total = 0;
    for (int c = 3; c < limit; ++c) {
        int bound = c / rad[c];
        if (bound <= 2)
            continue;
        for (int x : candidates) {
            // Choose x by its smaller radical, not its numerical value.
            int r = rad[x];
            if (r * (r + 1) >= bound)
                break;
            if (x >= c)
                continue;
            int s = rad[c - x];
            if (r < s && 1LL * r * s < bound && std::gcd(x, c) == 1)
                total += c;
        }
    }
    std::cout << total << '\n';
}
