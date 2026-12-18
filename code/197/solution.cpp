#include <cmath>
#include <iomanip>
#include <iostream>

constexpr long long scale = 1000000000;

long long step(long long value) {
    double x = double(value) / scale;
    return static_cast<long long>(std::floor(std::exp2(30.403243784 - x * x)));
}

int main() {
    // Store u_n in billionths, so equality of states is exact.
    long long previous = -scale, current = step(previous);
    while (true) {
        long long next = step(current);
        if (next == previous) break;
        previous = current;
        current = next;
    }
    long long sum = previous + current;
    std::cout << sum / scale << '.' << std::setfill('0') << std::setw(9) << sum % scale << '\n';
}
