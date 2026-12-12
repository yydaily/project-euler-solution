#include <iostream>
using namespace std;

long long largestPrimeFactor(long long n) {
    long long largest = 2;
    while (n % 2 == 0)
        n /= 2;

    for (long long d = 3; d <= n / d; d += 2) {
        while (n % d == 0) {
            largest = d;
            n /= d;
        }
    }
    // Any remaining factor greater than 1 must be prime.
    return n > 1 ? n : largest;
}

int main() {
    cout << largestPrimeFactor(600851475143) << '\n';
    return 0;
}
