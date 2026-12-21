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
    if (count == 1) return delta(square(r) + zeros);
    i64 total = 0;
    for (i64 y = r; y < 10*place; y += place) {
        std::string s = square(y);
        int pos = int(s.size()) - width - 1;
        int high = pos < 0 ? 0 : s[pos]-'0';
        if (high >= leading) {
            total += visit(y, place*10, count/10, width+1, high, zeros);
        } else {
            std::string tail = (pos < 0 ? "0" + s : s.substr(pos)) + zeros;
            i64 diff = delta(tail);
            total += (count/10 % mod)*diff % mod;
            if (pos < 0) total += delta(s + zeros) - diff;
        }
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
