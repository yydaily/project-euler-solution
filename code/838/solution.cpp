#include <iostream>
#include <algorithm>
#include <cmath>
#include <iomanip>
#include <sstream>
#include <vector>
std::string solve(int n) {
    std::vector<bool> composite(n+1);
    for (int p = 2; p*p <= n; ++p)
        if (!composite[p])
            for (int j = p*p; j <= n; j += p) composite[j] = true;

    double fixed = 0;
    for (int p = 3; p <= n; p += 10)
        if (!composite[p]) fixed += std::log(p);

    int lower = 1;
    while (lower <= n/lower/lower) ++lower;
    int blocks = (n/lower+1)/10;
    std::vector<double> nine(blocks+1);
    for (int i = 1; i <= blocks; ++i) {
        int q = 10*i-1;
        nine[i] = nine[i-1];
        if (!composite[q]) nine[i] += std::log(q);
    }
    double prefix = 0, best = n;
    for (int p = 7; p <= n; p += 10) {
        if (composite[p]) continue;
        // Try p as the smallest omitted prime ending in 7.
        if (p >= lower) best = std::min(best, prefix + nine[(n/p+1)/10]);
        if (prefix >= best) break;
        prefix += std::log(p);
    }
    std::ostringstream out;
    out << std::fixed << std::setprecision(6) << fixed + std::min(prefix, best);
    return out.str();
}

int main() {
    std::cout << solve(1000000) << '\n';
}
