#include <iostream>
#include <algorithm>
#include <iomanip>
#include <sstream>
#include <vector>
std::string solve(int n) {
    int size = (n+1)/2;
    std::vector<unsigned char> prime(size,1);
    std::vector<int> wide;
    prime[0] = 0;
    for (int p = 3; p*p <= n; p += 2)
        if (prime[p/2] != 0)
            for (int j = p*p/2; j < size; j += p) prime[j] = 0;

    // Store 2*frequency - original prime flag, initially the flag itself.
    int half = 1;
    while (2*half < size) half *= 2;
    long long score = 1;  // The final bit of 2 is certain.
    for (int level = 0; half > 0; ++level, half /= 2) {
        if (level == 5) {
            wide.assign(prime.begin(), prime.begin()+2*half);
        }
        for (int i = 0; i < half; ++i) {
            int left = level < 5 ? prime[i] : wide[i];
            int right = i+half >= size ? 0 : (level < 5 ? prime[i+half] : wide[i+half]);
            int ones = (right+1)/2;
            score += std::max(left/2, ones);
            if (level < 5) prime[i] += 2*ones;
            else wide[i] += 2*ones;
        }
    }
    int odd = (wide.empty() ? prime[0] : wide[0])/2;
    score += odd;  // The first guess is odd.
    std::ostringstream out;
    out << std::fixed << std::setprecision(8) << double(score)/(odd+1);
    return out.str();
}

int main() {
    std::cout << solve(100000000) << '\n';
}
