package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	store := NewStore()
	if err := store.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "加载数据失败: %v\n", err)
		os.Exit(1)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	var err error
	switch cmd {
	case "add-elder":
		err = cmdAddElder(store, args)
	case "add-service":
		err = cmdAddService(store, args)
	case "schedule":
		err = cmdSchedule(store, args)
	case "complete":
		err = cmdComplete(store, args)
	case "monthly":
		err = cmdMonthly(store, args)
	case "elder-stats":
		err = cmdElderStats(store, args)
	case "-h", "--help", "help":
		printUsage()
		return
	default:
		fmt.Fprintf(os.Stderr, "未知命令: %s\n\n", cmd)
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("街道养老服务中心管理工具")
	fmt.Println()
	fmt.Println("用法:")
	fmt.Println("  go run main.go <命令> [参数]")
	fmt.Println()
	fmt.Println("命令:")
	fmt.Println("  add-elder    添加老人档案")
	fmt.Println("  add-service  添加服务项目")
	fmt.Println("  schedule     安排服务")
	fmt.Println("  complete     标记服务完成")
	fmt.Println("  monthly      月度服务统计")
	fmt.Println("  elder-stats  老人服务统计")
	fmt.Println()
	fmt.Println("示例:")
	fmt.Println(`  go run main.go add-elder E001 王奶奶 --phone 138xxxx --age 78 --addr 某街道1号 --type 自理`)
	fmt.Println(`  go run main.go add-service S001 上门助浴 --type 助浴 --duration 60`)
	fmt.Println(`  go run main.go schedule E001 S001 --date 2024-03-20 --worker 李阿姨`)
	fmt.Println(`  go run main.go complete SCHED001 --feedback 好 --date 2024-03-20`)
	fmt.Println(`  go run main.go monthly --month 2024-03`)
	fmt.Println(`  go run main.go elder-stats E001`)
}

func cmdAddElder(store *Store, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("用法: add-elder <ID> <姓名> --phone <电话> --age <年龄> --addr <地址> --type <自理/半自理/不能自理>")
	}

	fs := flag.NewFlagSet("add-elder", flag.ContinueOnError)
	phone := fs.String("phone", "", "联系电话")
	age := fs.Int("age", 0, "年龄")
	addr := fs.String("addr", "", "地址")
	etype := fs.String("type", "", "老人类型：自理/半自理/不能自理")

	if err := fs.Parse(args[2:]); err != nil {
		return err
	}

	if *phone == "" {
		return fmt.Errorf("必须指定 --phone")
	}
	if *age <= 0 {
		return fmt.Errorf("必须指定有效的 --age")
	}
	if *addr == "" {
		return fmt.Errorf("必须指定 --addr")
	}
	if *etype == "" {
		return fmt.Errorf("必须指定 --type")
	}

	if err := ValidateElderType(*etype); err != nil {
		return err
	}

	elder := Elder{
		ID:    args[0],
		Name:  args[1],
		Phone: *phone,
		Age:   *age,
		Addr:  *addr,
		Type:  *etype,
	}

	if err := store.AddElder(elder); err != nil {
		return err
	}

	fmt.Printf("✅ 已添加老人档案: ID=%s, 姓名=%s, 年龄=%d, 类型=%s\n", elder.ID, elder.Name, elder.Age, elder.Type)
	return nil
}

func cmdAddService(store *Store, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("用法: add-service <ID> <名称> --type <助浴/送餐/陪医/家政/心理慰藉> --duration <时长分钟>")
	}

	fs := flag.NewFlagSet("add-service", flag.ContinueOnError)
	stype := fs.String("type", "", "服务类型：助浴/送餐/陪医/家政/心理慰藉")
	duration := fs.Int("duration", 0, "服务时长（分钟）")

	if err := fs.Parse(args[2:]); err != nil {
		return err
	}

	if *stype == "" {
		return fmt.Errorf("必须指定 --type")
	}
	if *duration <= 0 {
		return fmt.Errorf("必须指定有效的 --duration")
	}

	if err := ValidateServiceType(*stype); err != nil {
		return err
	}

	svc := Service{
		ID:       args[0],
		Name:     args[1],
		Type:     *stype,
		Duration: *duration,
	}

	if err := store.AddService(svc); err != nil {
		return err
	}

	fmt.Printf("✅ 已添加服务项目: ID=%s, 名称=%s, 类型=%s, 时长=%d分钟\n", svc.ID, svc.Name, svc.Type, svc.Duration)
	return nil
}

func cmdSchedule(store *Store, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("用法: schedule <老人ID> <服务ID> --date <YYYY-MM-DD> --worker <工作人员>")
	}

	fs := flag.NewFlagSet("schedule", flag.ContinueOnError)
	date := fs.String("date", "", "服务日期 YYYY-MM-DD")
	worker := fs.String("worker", "", "工作人员")

	if err := fs.Parse(args[2:]); err != nil {
		return err
	}

	if *date == "" {
		return fmt.Errorf("必须指定 --date")
	}
	if *worker == "" {
		return fmt.Errorf("必须指定 --worker")
	}

	if _, err := time.Parse("2006-01-02", *date); err != nil {
		return fmt.Errorf("日期格式错误，应为 YYYY-MM-DD: %v", err)
	}

	elderID := args[0]
	serviceID := args[1]

	scheduleID := fmt.Sprintf("SCH%s%s%s", strings.ReplaceAll(*date, "-", ""), elderID, serviceID)

	sch := Schedule{
		ID:        scheduleID,
		ElderID:   elderID,
		ServiceID: serviceID,
		Date:      *date,
		Worker:    *worker,
		Status:    ScheduleStatusPending,
	}

	if err := store.AddSchedule(sch); err != nil {
		return err
	}

	fmt.Printf("✅ 已安排服务: 安排ID=%s, 老人=%s, 服务=%s, 日期=%s, 工作人员=%s, 状态=%s\n",
		sch.ID, sch.ElderID, sch.ServiceID, sch.Date, sch.Worker, sch.Status)
	return nil
}

func cmdComplete(store *Store, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("用法: complete <安排ID> --feedback <好/一般/差> --date <YYYY-MM-DD>")
	}

	fs := flag.NewFlagSet("complete", flag.ContinueOnError)
	feedback := fs.String("feedback", "", "反馈：好/一般/差")
	date := fs.String("date", "", "服务日期 YYYY-MM-DD")

	if err := fs.Parse(args[1:]); err != nil {
		return err
	}

	if *feedback == "" {
		return fmt.Errorf("必须指定 --feedback")
	}
	if *date == "" {
		return fmt.Errorf("必须指定 --date")
	}

	if _, err := time.Parse("2006-01-02", *date); err != nil {
		return fmt.Errorf("日期格式错误，应为 YYYY-MM-DD: %v", err)
	}

	if err := ValidateFeedback(*feedback); err != nil {
		return err
	}

	completedAt := time.Now().Format("2006-01-02 15:04:05")

	if err := store.CompleteSchedule(args[0], *feedback, completedAt, *date); err != nil {
		return err
	}

	fmt.Printf("✅ 已标记完成: 安排ID=%s, 反馈=%s, 完成时间=%s\n", args[0], *feedback, completedAt)
	return nil
}

func cmdMonthly(store *Store, args []string) error {
	fs := flag.NewFlagSet("monthly", flag.ContinueOnError)
	month := fs.String("month", "", "月份 YYYY-MM")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *month == "" {
		return fmt.Errorf("必须指定 --month YYYY-MM")
	}

	if _, err := time.Parse("2006-01", *month); err != nil {
		return fmt.Errorf("月份格式错误，应为 YYYY-MM: %v", err)
	}

	schedules := store.GetSchedulesByMonth(*month)

	typeCount := make(map[string]int)
	typeComplete := make(map[string]int)

	for _, sch := range schedules {
		st := store.GetServiceTypeByID(sch.ServiceID)
		if st == "" {
			continue
		}
		typeCount[st]++
		if sch.Status == ScheduleStatusComplete {
			typeComplete[st]++
		}
	}

	fmt.Printf("📊 %s 月度服务统计\n", *month)
	fmt.Println(strings.Repeat("─", 50))
	fmt.Printf("%-12s %-10s %-10s %-10s\n", "服务类型", "总次数", "完成次数", "完成率")
	fmt.Println(strings.Repeat("─", 50))

	totalCount := 0
	totalComplete := 0

	for _, t := range ValidServiceTypes {
		count := typeCount[t]
		complete := typeComplete[t]
		totalCount += count
		totalComplete += complete

		var rate string
		if count > 0 {
			rate = fmt.Sprintf("%.1f%%", float64(complete)/float64(count)*100)
		} else {
			rate = "-"
		}
		fmt.Printf("%-12s %-10d %-10d %-10s\n", t, count, complete, rate)
	}

	fmt.Println(strings.Repeat("─", 50))
	var totalRate string
	if totalCount > 0 {
		totalRate = fmt.Sprintf("%.1f%%", float64(totalComplete)/float64(totalCount)*100)
	} else {
		totalRate = "-"
	}
	fmt.Printf("%-12s %-10d %-10d %-10s\n", "合计", totalCount, totalComplete, totalRate)
	return nil
}

func cmdElderStats(store *Store, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("用法: elder-stats <老人ID>")
	}

	elderID := args[0]

	elder, found := store.GetElder(elderID)
	if !found {
		return fmt.Errorf("老人ID不存在：%s", elderID)
	}

	now := time.Now()
	currentMonth := now.Format("2006-01")

	schedules := store.GetSchedulesByElderAndMonth(elderID, currentMonth)

	typeCount := make(map[string]int)
	totalCount := 0

	for _, sch := range schedules {
		st := store.GetServiceTypeByID(sch.ServiceID)
		if st == "" {
			continue
		}
		typeCount[st]++
		totalCount++
	}

	fmt.Printf("📋 老人服务统计（本月 %s）\n", currentMonth)
	fmt.Println(strings.Repeat("─", 50))
	fmt.Printf("老人ID: %s\n", elder.ID)
	fmt.Printf("姓名:   %s\n", elder.Name)
	fmt.Printf("年龄:   %d岁\n", elder.Age)
	fmt.Printf("类型:   %s\n", elder.Type)
	fmt.Printf("地址:   %s\n", elder.Addr)
	fmt.Println(strings.Repeat("─", 50))
	fmt.Printf("本月共接受服务: %d 次\n", totalCount)
	fmt.Println(strings.Repeat("─", 50))
	fmt.Printf("%-12s %-10s %-10s\n", "服务类型", "次数", "占比")
	fmt.Println(strings.Repeat("─", 50))

	for _, t := range ValidServiceTypes {
		count := typeCount[t]
		var ratio string
		if totalCount > 0 {
			ratio = fmt.Sprintf("%.1f%%", float64(count)/float64(totalCount)*100)
		} else {
			ratio = "-"
		}
		fmt.Printf("%-12s %-10d %-10s\n", t, count, ratio)
	}

	fmt.Println(strings.Repeat("─", 50))

	fmt.Println("\n本月服务明细:")
	if len(schedules) == 0 {
		fmt.Println("  暂无服务记录")
	} else {
		for _, sch := range schedules {
			st := store.GetServiceTypeByID(sch.ServiceID)
			svc, _ := store.GetService(sch.ServiceID)
			fmt.Printf("  [%s] %s - %s(%s) - 工作人员:%s - 状态:%s",
				sch.Date, sch.ID, svc.Name, st, sch.Worker, sch.Status)
			if sch.Status == ScheduleStatusComplete {
				fmt.Printf(" - 反馈:%s 完成:%s", sch.Feedback, sch.CompletedAt)
			}
			fmt.Println()
		}
	}

	_ = strconv.Itoa(0)
	return nil
}
