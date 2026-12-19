#include <algorithm>
#include <iostream>
#include <numeric>
#include <string>
#include <vector>

std::vector<int> lengths(long long n, int base, int step) {
    std::vector<int> result;
    for (; n; n /= base) {
        int count = 0;
        for (long long x = n; x; x /= step) count++;
        result.push_back(count);
    }
    return result;
}

std::string count(long long n) {
    auto rows = lengths(n, 2, 3), cols = lengths(n, 3, 2);
    int cells = std::accumulate(rows.begin(), rows.end(), 0);
    // Cancel the hook lengths before multiplying the remaining prime factors.
    std::vector<int> power(cells+1);
    auto factor = [&](int x, int sign) {
        for (int p = 2; p*p <= x; p++)
            while (x%p == 0) {
                power[p] += sign;
                x /= p;
            }
        if (x > 1) power[x] += sign;
    };
    for (int x = 2; x <= cells; x++) factor(x, 1);
    for (int i = 0; i < (int)rows.size(); i++)
        for (int j = 0; j < rows[i]; j++)
            factor(rows[i]-j+cols[j]-i-1, -1);

    std::string digits = "1";
    for (int p = 2; p <= cells; p++) {
        for (int k = 0; k < power[p]; k++) {
            int carry = 0;
            for (char& c : digits) {
                carry += (c-'0')*p;
                c = '0'+carry%10;
                carry /= 10;
            }
            for (; carry; carry /= 10) digits += char('0'+carry%10);
        }
    }
    std::reverse(digits.begin(), digits.end());
    return digits;
}

int main() {
    auto s = count(1000000000000000000LL);
    auto top = std::to_string(std::stoll(s.substr(0, 11)) + (s[11] >= '5'));
    std::cout << top[0] << '.' << top.substr(1, 10) << 'e'
              << s.size()-1+(top.size() > 11) << '\n';
}
