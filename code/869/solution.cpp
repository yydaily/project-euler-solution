#include <iostream>
#include <algorithm>
#include <iomanip>
#include <sstream>
#include <vector>
std::string solve(int n) {
    int size = (n+1)/2;
    std::vector<bool> prime(size,true);
    prime[0] = false;
    for (int p = 3; p*p <= n; p += 2)
        if (prime[p/2])
            for (int j = p*p/2; j < size; j += p) prime[j] = false;

    std::vector<int> freq(size);
    for (int i = 0; i < size; ++i) freq[i] = prime[i];
    int half = 1;
    while (2*half < size) half *= 2;
    long long score = 1;  // The final bit of 2 is certain.
    for (; half > 0; half /= 2) {
        for (int i = 0; i < half; ++i) {
            int ones = i+half < size ? freq[i+half] : 0;
            int zeros = freq[i]-prime[i];  // Exclude already finished primes.
            score += std::max(zeros, ones);
            freq[i] += ones;
        }
    }
    score += freq[0];  // The first guess is odd.
    std::ostringstream out;
    out << std::fixed << std::setprecision(8) << double(score)/(freq[0]+1);
    return out.str();
}

int main() {
    std::cout << solve(100000000) << '\n';
}
