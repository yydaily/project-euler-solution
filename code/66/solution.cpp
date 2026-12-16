#include "../template/bigint.cpp"
#include <cmath>
#include <iostream>

BigInteger minimalX(int D) {
    int root = static_cast<int>(std::sqrt(D));
    if (root * root == D)
        return 0;

    int m = 0, d = 1;
    BigInteger previous = 0, current = 1;
    for (int k = 1; ; ++k) {
        int a = (root + m) / d;
        BigInteger next = current * a + previous;
        previous = current;
        current = next;

        m = a * d - m;
        d = (D - m * m) / d;
        // After k terms, p_k^2 - D*q_k^2 = (-1)^k * d.
        if (k % 2 == 0 && d == 1)
            return current;
    }
}

int main() {
    BigInteger best = 0;
    int answer = 0;
    for (int D = 2; D <= 1000; ++D) {
        BigInteger x = minimalX(D);
        if (x > best) {
            best = x;
            answer = D;
        }
    }
    std::cout << answer << '\n';
}
