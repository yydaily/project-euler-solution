#include <iostream>
#include <iomanip>
#include <sstream>
std::string solve(int a, int b) {
    double area = 1;
    for (int k = 1; k <= a*b; ++k) {
        area *= double(1+(k-1)%a)/k;
        area *= double(1+(k-1)%b)/k;
    }
    std::ostringstream out;
    out << std::scientific << std::setprecision(10) << area;
    return out.str();
}

int main() {
    std::cout << solve(5, 8) << '\n';
}
