#include <iostream>
using namespace std;

int divisorCount(int n) {
    int count = 0;
    for (int d = 1; d * d <= n; ++d) {
        if (n % d == 0)
            count += (d * d == n) ? 1 : 2;
    }
    return count;
}

int main() {
    for (int n = 1; ; ++n) {
        int a = n, b = n + 1;
        if (a % 2 == 0)
            a /= 2;
        else
            b /= 2;

        // The two factors are coprime, so their divisor counts multiply.
        if (divisorCount(a) * divisorCount(b) > 500) {
            cout << a * b << '\n';
            return 0;
        }
    }
}
