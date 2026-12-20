#include <iostream>
#include <vector>

long long coinSum(long long step, long long modulus) {
    long long total = 0;
    while (step != 0) {
        total += step;
        // The next step is -modulus reduced modulo the old step.
        long long remainder = modulus % step;
        modulus = step;
        step = remainder == 0 ? 0 : step-remainder;
    }
    return total;
}

int main() {
    std::cout << coinSum(1504170715041707LL, 4503599627370517LL) << '\n';
}
