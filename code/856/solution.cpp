#include <iostream>
#include <array>
#include <iomanip>
#include <sstream>
double memo[5*14*14*14*14];

double expected(std::array<int,5> counts, int last) {
    int key = last, left = 0;
    for (int r = 1; r <= 4; ++r) {
        key = 14*key+counts[r];
        left += r*counts[r];
    }
    if (left == 0) return 0;
    if (memo[key] > 0) return memo[key];
    double value = 1;
    for (int r = 1; r <= 4; ++r) {
        int ways = r*(counts[r] - (last == r ? 1 : 0));
        if (ways == 0) continue;
        --counts[r];
        ++counts[r-1];
        value += ways*expected(counts,r-1)/left;
        --counts[r-1];
        ++counts[r];
    }
    memo[key] = value;
    return value;
}

std::string solve() {
    std::ostringstream out;
    out << std::fixed << std::setprecision(8) << expected({0,0,0,0,13},0);
    return out.str();
}

int main() {
    std::cout << solve() << '\n';
}
