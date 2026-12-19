#include <iostream>
#include <vector>

long long gcd(long long a, long long b) {
    while (b != 0) {
        long long r = a%b;
        a = b;
        b = r;
    }
    return a;
}

long long solve(long long n) {
    long long total = 0;
    for (long long y = 1; y*y*y*y <= n; y++) {
        for (long long x = 1; x <= y; x++) {
            long long square = (x+y)*(x+y);
            long long b = y*y*square;
            if (b > n) break;
            if (gcd(x,y) != 1) continue;
            long long a = x*x*square, c = x*x*y*y;
            long long k = n/b;
            total += (a+b+c)*(k*(k+1)/2);
        }
    }
    return total;
}

int main() {
    std::cout << solve(1000000000) << '\n';
}
