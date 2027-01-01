#include <iostream>
#include <vector>
#include <utility>
#include <sstream>
#include <iomanip>
std::string solve(int index) {
    std::vector<long long> losing(128);
    // Strict prefix minima, stored as numerator and denominator indices.
    std::vector<std::pair<int,int>> records;
    losing[0] = 1;
    long long a = 1, b = 1;
    int i = 0, j = 0;
    for (int t = 2; t <= index; ++t) {
        long long num = 0, den = 1;
        if (!records.empty()) {
            num = losing[records.back().first];
            den = losing[records.back().second];
        }
        int first = i;
        for (;; ++i) {
            long long x = losing[i];
            if (x*b > a*losing[j]) {
                if (num == 0 || x*den < num*losing[j]) {
                    records.emplace_back(i, j);
                    num = x;
                    den = losing[j];
                }
                if (++j > first) break;
            } else first = i;
            if (i+1 == losing.size()) losing.resize(2*losing.size());
            losing[i+1] = x+losing[j];
        }
        // At equality the previous step size still suffices. Resume here.
        i = records.back().first;
        j = records.back().second;
        records.pop_back();
        a = num;
        b = den;
    }
    std::ostringstream out;
    out << std::fixed << std::setprecision(10) << double(a)/b;
    return out.str();
}

int main() {
    std::cout << solve(123456) << '\n';
}
