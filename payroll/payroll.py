def payslip(employee, hours_worked):
    hourly_rate = employee["hourly_rate"]
    standard_week = 40
    overtime_multiplier = 1.5
    standard_hours = min(hours_worked, standard_week)
    overtime_hours = max(hours_worked - standard_week, 0)
    gross = standard_hours * hourly_rate + overtime_hours * hourly_rate * overtime_multiplier

    weekly_allowance = 240
    taxable = max(gross - weekly_allowance, 0)
    basic_band = 700
    basic_rate = 0.2
    higher_rate = 0.4
    if taxable <= basic_band:
        income_tax = taxable * basic_rate
    else:
        income_tax = basic_band * basic_rate + (taxable - basic_band) * higher_rate

    insurance_threshold = 242
    insurance_rate = 0.12
    national_insurance = max(gross - insurance_threshold, 0) * insurance_rate

    pension = 0
    pension_rate = 0.05
    if employee["pension_opt_in"]:
        pension = gross * pension_rate

    student_loan = 0
    if employee["student_loan"]:
        repayment_threshold = 480
        repayment_rate = 0.09
        if gross > repayment_threshold:
            student_loan = (gross - repayment_threshold) * repayment_rate

    deductions = income_tax + national_insurance + pension + student_loan
    net = gross - deductions

    lines = [
        f"Payslip for {employee['name']}",
        f"Hours: {standard_hours} standard, {overtime_hours} overtime",
        f"Gross pay: {gross:.2f}",
        f"Income tax: {income_tax:.2f}",
        f"National insurance: {national_insurance:.2f}",
    ]
    if pension:
        lines.append(f"Pension: {pension:.2f}")
    if student_loan:
        lines.append(f"Student loan: {student_loan:.2f}")
    lines.append(f"Net pay: {net:.2f}")
    return "\n".join(lines)
