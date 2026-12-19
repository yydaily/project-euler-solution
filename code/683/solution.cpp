#include <iostream>
#include <vector>
#include <cmath>
#include <iomanip>
#include <sstream>
#include <string>

double solve(int n) {
    double pi = std::acos(-1.0);
    double total = 0;
    for (int m = 2; m <= n; ++m) {
        double mean = 0, derivative = 0;
        for (int k = 1; k < m; ++k) {
            double s = std::sin(pi*k/m);
            double z = 4.0/3*s*s;
            double inv = 1/(z*(2-z));
            mean += inv;
            derivative += inv*(inv-1);
        }
        total += mean + 2*(mean*mean + derivative);
    }
    return total;
}

int main() {
    std::ostringstream out;
    out << std::scientific << std::setprecision(8) << solve(500);
    std::string s = out.str();
    std::cout << s.substr(0, s.find('e')+1) << std::stoi(s.substr(s.find('e')+1)) << '\n';
}
