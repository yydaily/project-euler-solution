#include <iostream>
#include <algorithm>
#include <iomanip>
#include <sstream>
#include <vector>
double rolls(int n) {
    std::vector<double> cost(n), next(n);
    for (int t = 0; t < 32; ++t) {
        for (int x = 1; x < n; ++x)
            next[x] = x + std::min(cost[5*x%n]/5, cost[6*x%n]/6);
        cost.swap(next);
    }
    return cost[1];
}

std::string solve(int limit) {
    double total = 0;
    for (int n = 2; n <= limit; ++n) total += rolls(n);
    std::ostringstream out;
    out << std::fixed << std::setprecision(6) << total;
    return out.str();
}

int main() {
    std::cout << solve(1000) << '\n';
}
