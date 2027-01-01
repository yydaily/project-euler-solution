#include <iostream>
#include <string>
#include <algorithm>
using i64 = long long;
const i64 mod = 1000000007;

std::string square(i64 r) {
    __int128 v = (__int128)r * r;
    std::string s;
    while (v) {
        s += char('0' + v % 10);
        v /= 10;
    }
    std::reverse(s.begin(), s.end());
    return s;
}

i64 value(const std::string& s) {
    i64 v = 0;
    for (char c : s) v = (v*10 + c-'0') % mod;
    return v;
}

i64 delta(std::string digits) {
    i64 old = value(digits);
    return (std::next_permutation(digits.begin(), digits.end()) ? value(digits) : 0) - old;
}

i64 visit(i64 r, i64 place, i64 count, int width, int leading, const std::string& zeros) {
    std::string s = square(r);
    if (count == 1) return delta(s + zeros);
    int pos = int(s.size()) - width - 1;
    int high = pos < 0 ? 0 : s[pos]-'0';
    int step = 2*(r % 5), period = step == 0 ? 1 : 5;
    std::string suffix = s.substr(pos+1) + zeros;
    i64 total = 0;
    for (int d = 0; d < period; ++d) {
        if (high >= leading) {
            // Equal next digits may give different higher digits.
            for (i64 y = r + d*place; y < 10*place; y += period*place)
                total += visit(y, place*10, count/10, width+1, high, zeros);
        } else {
            i64 diff = delta(char('0'+high) + suffix);
            total += (count/period % mod)*diff % mod;
            if (d == 0 && pos < 0) total += delta(suffix) - diff;
        }
        high = (high + step) % 10;
    }
    return total % mod;
}

i64 solve(int k) {
    i64 n = 1;
    for (int i = 0; i < k; ++i) n *= 10;
    i64 x = n % mod;
    i64 total = x*(x-1) % mod * (2*x-1) % mod * 166666668 % mod;
    for (int t = 0; t < k; ++t) {
        n /= 10;
        for (int r = 1; r <= 9; ++r)
            total += visit(r, 10, n, 1, r*r%10, std::string(2*t, '0'));
    }
    return (total % mod + mod) % mod;
}

int main() {
    std::cout << solve(16) << '\n';
}
