#include <iostream>

int main() {
    // At index k the pair is (F[2k], F[2k+1]).
    long long a = 1, b = 2;
    for (int k = 1; k < 15; ++k) {
        a += b;
        b += a;
    }
    std::cout << a * b << '\n';
}
