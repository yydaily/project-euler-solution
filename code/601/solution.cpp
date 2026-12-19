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


long long solve() {
    long long multiple = 1, total = 0;
    for (int s = 1; s <= 31; ++s) {
        long long upper = (1LL << (2*s)) - 2;
        long long next = multiple/gcd(multiple, s+1)*(s+1);
        total += upper/multiple - upper/next;
        multiple = next;
    }
    return total;
}

int main() {
    std::cout << solve() << '\n';
}
