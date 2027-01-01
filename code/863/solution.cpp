#include <iostream>
#include <algorithm>
#include <iomanip>
#include <sstream>
double rolls(int n) {
    long long five[32], six[32];
    five[0] = six[0] = 1;
    for (int i = 1; i < 32; ++i) {
        five[i] = five[i-1]*5 % n;
        six[i] = six[i-1]*6 % n;
    }
    double cost[33]{};
    for (int t = 31; t >= 0; --t) {
        for (int i = 0; i <= t; ++i) {
            long long x = five[i]*six[t-i] % n;
            cost[i] = x + std::min(cost[i+1]/5, cost[i]/6);
        }
    }
    return cost[0];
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
