#include <cmath>
#include <iostream>
#include <numeric>

int contribution(int n) {
    int k = static_cast<int>(n / std::exp(1.0));
    // Compare P(k+1) / P(k) with 1 using logarithms.
    if (std::log(double(n) / (k + 1)) > k * std::log1p(1.0 / k)) ++k;

    int denominator = k / std::gcd(n, k);
    for (int p : {2, 5}) {
        while (denominator % p == 0) denominator /= p;
    }
    return denominator == 1 ? -n : n;
}

int main() {
    int total = 0;
    for (int n = 5; n <= 10000; ++n) total += contribution(n);
    std::cout << total << '\n';
}
