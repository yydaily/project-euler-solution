#include <iostream>
#include <vector>

long long factorialTwos(long long n) {
    return n-__builtin_popcountll(n);
}

long long solve(long long n) {
    return 904961*factorialTwos((n+1)/2)+factorialTwos(n/2);
}

int main() {
    std::cout << solve(1000000000000LL) << '\n';
}
