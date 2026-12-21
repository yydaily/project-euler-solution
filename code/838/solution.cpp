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

    std::vector<double> nine(n+1);
    double fixed = 0;
    for (int p = 2; p <= n; ++p) {
        nine[p] = nine[p-1];
        if (composite[p]) continue;
        if (p%10 == 3) fixed += std::log(p);
        if (p%10 == 9) nine[p] += std::log(p);
    }
    double prefix = 0, best = n;
    for (int p = 7; p <= n; p += 10) {
        if (composite[p]) continue;
        // Try p as the smallest omitted prime ending in 7.
        if (p > n/p/p) best = std::min(best, prefix + nine[n/p]);
        prefix += std::log(p);
    }
    std::ostringstream out;
    out << std::fixed << std::setprecision(6) << fixed + std::min(prefix, best);
    return out.str();
}

int main() {
    std::cout << solve(1000000) << '\n';
}
