#include <iostream>
using namespace std;

int gcd(int a, int b) {
    while (b != 0) {
        int remainder = a % b;
        a = b;
        b = remainder;
    }
    return a;
}

int main() {
    const int limit = 20;
    // Every number in the lower half has a multiple in the upper half.
    int ans = limit;
    for (int i = limit - 1; i > limit / 2; --i)
        ans = ans / gcd(ans, i) * i;
    cout << ans << '\n';
    return 0;
}
