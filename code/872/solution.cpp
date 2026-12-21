#include <iostream>

long long solve() {
    long long root = 1, target = 1;
    for (int i = 0; i < 17; ++i) {
        root *= 10;
        target *= 9;
    }
    long long sum = root;
    for (long long d = root - target; d > 0; ) {
        d &= d - 1;
        sum += target + d;
    }
    return sum;
}

int main() {
    std::cout << solve() << '\n';
}
