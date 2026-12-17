#include <iostream>

long long tilings(int length) {
    // F(-3), F(-2), F(-1), F(0). Only the empty row has one tiling.
    long long a = 0, b = 0, c = 0, d = 1;
    for (int n = 1; n <= length; ++n) {
        long long next = a + b + c + d;
        a = b;
        b = c;
        c = d;
        d = next;
    }
    return d;
}

int main() {
    std::cout << tilings(50) << '\n';
}
