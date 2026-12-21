#include <iostream>
#include <vector>
#include <iomanip>

long long roundedExpectation(long long n, long long k) {
    long long pairs = k*n*(2*k-1)*(2*k*n+k-3);
    long long denominator = 3*(k*n+k-1);
    return k*n + (pairs+denominator/2)/denominator;
}

int main() {
    std::cout << roundedExpectation(1000000,10) << '\n';
}
