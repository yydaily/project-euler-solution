#include <cmath>
#include <iomanip>
#include <sstream>
#include <iostream>

int main() {
    constexpr int k = 20;
    constexpr double n = 1e14;
    constexpr double gamma = 0.57721566490153286;
    double h = std::log(n + k) + gamma + 0.5 / (n + k);
    double choose = 1;
    for (int i = 1; i <= k; i++) {
        choose *= (n + i) / i;
        h -= 1.0 / i;
    }
    std::ostringstream out;
    out << std::scientific << std::setprecision(9) << choose * h;
    std::string result = out.str();
    result.erase(result.find('+'), 1);
    std::cout << result << '\n';
}
