#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>

void mark(std::vector<unsigned char>& bits, int size, int k) {
    int i = std::min(k, size-k);
    bits[i >> 3] |= 1 << (i & 7);
}

int solve(int n) {
    int size = n*n;
    std::vector<unsigned char> bits(size/16+1);
    for (int a = 1; a <= n; ++a) {
        for (int b = a; b <= n; ++b) mark(bits, size, a*b);
        for (int b = 1; b < n-a; ++b) {
            int c = n-a-b, ab = 2*a*b;
            mark(bits, size, a*a+c*c+ab);
            if (b > c) mark(bits, size, a*a+ab);
            if (a <= b) {
                mark(bits, size, a*a+b*b);
                mark(bits, size, c*c+ab);
                if (b <= c) {
                    mark(bits, size, a*a+b*b+c*c);
                    mark(bits, size, a*b+b*c+c*a);
                }
            }
        }
    }

    // Subtract one for each threshold (3, 2, 1) met by a given k.
    int total = 4*(size+1);
    for (int threshold = 3; threshold >= 2; --threshold) {
        if (threshold == 2) {
            std::fill(bits.begin(), bits.end(), 0);
            mark(bits, size, 0);
            for (int a = 1; a < n; ++a) {
                mark(bits, size, a*a);
                mark(bits, size, 2*a*(n-a));
            }
        }
        for (int x : bits)
            for (; x; x &= x-1) total -= 2;
        if (size%2 == 0) total += (bits.back() >> ((size/2)&7)) & 1;
    }
    return total - 2;
}

int main() {
    std::cout << solve(10000) << '\n';
}
