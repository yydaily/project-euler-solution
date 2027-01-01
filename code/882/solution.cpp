#include <algorithm>
#include <iostream>

long long weighted(int x, int v, int unit, int n) {
    long long total = (long long)x*v;
    if (x <= n/2) {
        // Append a zero or a one to the binary representation of x.
        total += weighted(2*x, std::max(v/2, v-unit), unit, n);
        if (2*x < n) total += weighted(2*x+1, v+unit, unit, n);
    }
    return total;
}

long long solve(int n) {
    if (n == 0) return 0;
    int unit = 1;
    while (unit <= n) unit *= 2;
    long long total = weighted(1, unit, unit, n);
    return (total + unit - 1) / unit;
}

int main() {
    std::cout << solve(100000) << '\n';
}
