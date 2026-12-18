#include <iostream>

using namespace std;
using i64 = long long;

i64 solve(int pairs) {
    // x = n+1. Both increasing Pell orbits have predecessor x=1.
    i64 a = 2, b = 4, prevA = 1, prevB = 1, total = 0;
    for (int i = 0; i < pairs; ++i) {
        total += a + b - 2;
        i64 nextA = 6 * a - prevA, nextB = 6 * b - prevB;
        prevA = a;
        prevB = b;
        a = nextA;
        b = nextB;
    }
    return total;
}

int main() {
    cout << solve(20) << '\n';
}
