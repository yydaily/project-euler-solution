#include <iostream>
#include <vector>
#include <cmath>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}


void generate(int bound, std::vector<int>& offsets, std::vector<int>& legs, bool fill) {
    for (int m = 2; m*m <= bound; ++m) {
        for (int r = 1+m%2; r < m; r += 2) {
            int a = m*m-r*r, b = 2*m*r;
            if (a+b > bound) break;
            if (gcd(m, r) != 1) continue;
            for (int k = 1; k <= bound/(a+b); ++k) {
                int x = k*a, y = k*b;
                if (2*x <= bound) {
                    if (fill) legs[--offsets[x]] = y;
                    else ++offsets[x];
                }
                if (2*y <= bound) {
                    if (fill) legs[--offsets[y]] = x;
                    else ++offsets[y];
                }
            }
        }
    }
}

long long solve(int perimeter) {
    int bound = perimeter/2, size = bound/2+2;
    std::vector<int> offsets(size), legs;
    generate(bound, offsets, legs, false);
    for (int i = 1; i < size; ++i) offsets[i] += offsets[i-1];
    legs.resize(offsets[size-1]);
    generate(bound, offsets, legs, true);

    long long total = 0;
    for (int x = 1; x <= bound/2; ++x) {
        int start = offsets[x], end = offsets[x+1];
        if (end-start < 2) continue;
        for (int i = start; i < end; ++i) {
            long long y = legs[i];
            if (2*y+x >= bound) continue;
            long long side = (long long)std::sqrt((long long)x*x + y*y);
            long long room = bound-x-side;
            if (room <= y) continue;
            for (int j = start; j < end; ++j) {
                long long h = legs[j]-y;
                if (h <= y || h > room) continue;
                long long square = 4L*x*x + h*h;
                long long diag = (long long)std::sqrt(square);
                if (diag*diag == square) total += 2*(x+h+side);
            }
        }
    }
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
