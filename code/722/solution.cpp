#include <iostream>
#include <vector>
#include <cmath>
#include <iomanip>
#include <sstream>

double solve() {
    double t = -std::log1p(-1.0 / (1 << 25));
    double zeta = 0, factorial = 1;
    for (int j = 32; j >= 1; --j) zeta += 1 / std::pow((double) j, 16);
    for (int i = 2; i <= 15; ++i) factorial *= i;
    return factorial * zeta / std::pow(t, 16);
}

int main() {
    std::ostringstream out;
    out << std::scientific << std::setprecision(12) << solve();
    std::string result = out.str();
    result.erase(result.find('+'), 1);
    std::cout << result << '\n';
}
