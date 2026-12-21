#include <iostream>
#include <iomanip>
#include <stdexcept>
#include <string>
#include <vector>

int main() {
    using Integer = __int128;
    const std::string digits = "1234567890123456789";
    std::vector<Integer> count(1), value(1);
    Integer prefix = 0;
    int sum = 0;
    for (char ch : digits) {
        int limit = ch-'0';
        std::vector<Integer> c(count.size()+9), v(c.size());
        for (size_t s = 0; s < count.size(); ++s) {
            for (int d = 0; d <= 9; ++d) {
                c[s+d] += count[s];
                v[s+d] += 10*value[s] + d*count[s];
            }
        }
        for (int d = 0; d < limit; ++d) {
            ++c[sum+d];
            v[sum+d] += 10*prefix+d;
        }
        prefix = 10*prefix+limit;
        sum += limit;
        count.swap(c);
        value.swap(v);
    }
    value[sum] += prefix;
    Integer lower = 0;
    for (size_t s = 1; s < value.size(); ++s) lower += value[s]/s;

    // F lies between lower and lower + number of digit sums.
    Integer scale = 1;
    int exponent = 12;
    while (lower/scale >= 10000000000000LL) {
        scale *= 10;
        ++exponent;
    }
    Integer rounded = (lower+scale/2)/scale;
    if (rounded != (lower+value.size()+scale/2)/scale)
        throw std::logic_error("Insufficient rounding bound");
    std::string s = std::to_string((long long)rounded);
    std::cout << s[0] << '.' << s.substr(1) << 'e' << exponent << '\n';
}
