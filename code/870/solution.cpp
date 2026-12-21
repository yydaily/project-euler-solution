#include <iostream>
#include <vector>
#include <sstream>
#include <iomanip>
std::string solve(int index) {
    std::vector<long long> losing;
    long long a = 1, b = 1;
    for (int t = 2; t <= index; ++t) {
        losing.clear();
        losing.push_back(1);
        long long num = 0, den = 1;
        int j = 0, first = 0;
        for (int i = 0; ; ++i) {
            long long x = losing[i];
            if (x*b > a*losing[j]) ++j;
            else first = i;
            if (j > 0 && (num == 0 || x*den < num*losing[j-1])) {
                num = x;
                den = losing[j-1];
            }
            // Later candidate ratios are weighted averages of earlier ones.
            if (j > first) break;
            losing.push_back(x+losing[j]);
        }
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
