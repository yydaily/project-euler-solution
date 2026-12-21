#include <iostream>
#include <sstream>
#include <iomanip>
using Int = long long;

Int ceilingBlock(Int x) {
    Int b = 3;
    while (b < x) b *= 2;
    return b;
}

double probability(Int m, Int n) {
    if (m == 1) return 1;
    if (n == 1) return 1.0/m;
    if (m == 2) return 1-0.5/n;
    if (n == 2) return 1.5/m;
    Int bound = ceilingBlock(n);
    double b = bound;
    if (m > bound) return b/m*(1-b/(3*n));
    double a = ceilingBlock(m);
    return 1-a/n*(3-a/m)/6;
}

std::string solve() {
    double total = 0;
    Int m = 1;
    for (int i = 0; i <= 20; ++i) {
        Int n = 1;
        for (int j = 0; j <= 20; ++j) {
            total += probability(m,n);
            n *= 5;
        }
        m *= 7;
    }
    std::ostringstream out;
    out << std::fixed << std::setprecision(8) << total;
    return out.str();
}

int main() {
    std::cout << solve() << '\n';
}
