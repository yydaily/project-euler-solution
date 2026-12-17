#include <iostream>

bool isPrime(int n) {
    if (n % 2 == 0)
        return n == 2;
    for (int d = 3; d * d <= n; d += 2)
        if (n % d == 0)
            return false;
    return n > 1;
}

int main() {
    int count = 0;
    for (int k = 1; ; ++k) {
        int p = 3 * k * (k + 1) + 1; // (k+1)^3 - k^3
        if (p >= 1000000)
            break;
        if (isPrime(p))
            ++count;
    }
    std::cout << count << '\n';
}
