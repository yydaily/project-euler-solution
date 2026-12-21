#include <iostream>

using U = unsigned long long;

U triangle(int t) {
    return t < 0 ? 0 : (t+1)*(t+2)/2;
}

U ways(int t, int a, int b, int c) {
    return triangle(t)
        - triangle(t-a-1) - triangle(t-b-1) - triangle(t-c-1)
        + triangle(t-a-b-2) + triangle(t-b-c-2) + triangle(t-c-a-2)
        - triangle(t-a-b-c-3);
}

U solve(int days) {
    int a = 1, b = 0;
    for (int i = 1; i < days; ++i) {
        int next = 2*b;
        b += a;
        a = next;
    }
    U lines = (U)(a+1)*(b+1)*(b+1) - (U)a*b*b;
    // Inclusion-exclusion modulo 2^64. The answer fits in 63 bits.
    U triples = 0;
    for (int mask = 0; mask < 8; ++mask) {
        int x = mask & 1, y = (mask >> 1) & 1, z = mask >> 2;
        for (int t = 0; t <= a+2*b-x-y-z; ++t) {
            U term = ways(t, a-x, b-y, b-z)
                   * ways(t, b-x, a-y, b-z)
                   * ways(t, b-x, b-y, a-z);
            if ((x+y+z) % 2 == 0) triples += term;
            else triples -= term;
        }
    }
    return 3*lines*lines - 2*triples;
}

int main() {
    std::cout << solve(16) << '\n';
}
