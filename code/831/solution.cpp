#include <iostream>
#include <algorithm>
#include <string>
using Wide = __int128;

Wide scaled(int m) {
    // Weights from [x^5] (1+x)^5 (3x+5x^2+5x^3+3x^4+x^5)^j.
    const int weight[] = {1, 131, 733, 1305, 945, 243};
    Wide choose = 1, sum = 1;
    for (int j = 1; j <= 5; ++j) {
        choose = choose * (m-j+1) / j;
        sum += choose*weight[j];
    }
    return sum;
}

std::string solve(int m) {
    std::string digits;
    for (Wide x = scaled(m); x; x /= 7)
        digits.push_back(char('0' + x%7));
    std::reverse(digits.begin(), digits.end());
    return digits.substr(0, 10);
}

int main() {
    std::cout << solve(142857) << '\n';
}
