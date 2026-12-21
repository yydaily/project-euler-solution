#include <iostream>
#include <algorithm>
#include <climits>
#include <vector>
long long solve(int n) {
    int unit = 1;
    while (unit <= n) unit *= 2;
    std::vector<int> value(n+1);
    long long total = 0;
    for (int x = 1; x <= n; ++x) {
        int low = 0, high = INT_MAX;
        for (int bit = 1; bit <= x; bit *= 2) {
            int y = x / (2*bit) * bit + x % bit;
            if ((x & bit) != 0) low = std::max(low, value[y]);
            else high = std::min(high, value[y]);
        }
        int step = unit;
        while ((low / step + 1) * step >= high) step /= 2;
        value[x] = (low / step + 1) * step;
        total += (long long)x * value[x];
    }
    return (total + unit - 1) / unit;
}

int main() {
    std::cout << solve(100000) << '\n';
}
