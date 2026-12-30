#include <iostream>
#include <array>

const long long MOD = 1000000123;

// Only the sum of signs affects the geometric series.
std::array<long long, 21> buildSeries() {
    std::array<long long, 21> sums{};
    for (int s = -10; s <= 10; s++) {
        long long power = s, series = 1;
        for (int u = 1; u <= 39; u++) {
            series = series*(1+power)%MOD;
            power = power*power%MOD;
            sums[s+10] += series;
        }
    }
    return sums;
}

const auto totals = buildSeries();

// s counts signed choices per digit, first excludes a leading zero.
long long visit(int digit, int s, int first, int weight) {
    if (digit == 10) return weight*first*totals[s+10]%MOD;
    int delta = digit == 0 ? 0 : 1;
    long long result = visit(digit+1, s+1, first+delta, weight);
    if (digit%2 == 0) {
        result += visit(digit+1, s-1, first-delta, weight);
    } else {
        result -= visit(digit+1, s-1, first-delta, weight);
        result += visit(digit+1, s, first, 2*weight);
    }
    return result%MOD;
}

long long solve() {
    long long result = (visit(0, 0, 0, 1)+MOD)%MOD;
    for (int i = 0; i < 10; i++) result = (result+result%2*MOD)/2;
    return result;
}

int main() {
    std::cout << solve() << '\n';
}
